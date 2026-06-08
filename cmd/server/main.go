package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/vicbl/pulsar/internal/auth"
	"github.com/vicbl/pulsar/internal/broker"
	"github.com/vicbl/pulsar/internal/channel"
	channelrepo "github.com/vicbl/pulsar/internal/channel/repository"
	"github.com/vicbl/pulsar/internal/config"
	"github.com/vicbl/pulsar/internal/message"
	messagerepo "github.com/vicbl/pulsar/internal/message/repository"
	"github.com/vicbl/pulsar/internal/presence"
	"github.com/vicbl/pulsar/internal/storage"
	"github.com/vicbl/pulsar/internal/user"
	userrepo "github.com/vicbl/pulsar/internal/user/repository"
	"github.com/vicbl/pulsar/internal/websocket"
	"github.com/vicbl/pulsar/internal/workspace"
	workspacerepo "github.com/vicbl/pulsar/internal/workspace/repository"
	"github.com/vicbl/pulsar/pkg/logger"
	"github.com/vicbl/pulsar/pkg/telemetry"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	log, err := logger.New(cfg.LogLevel)
	if err != nil {
		return fmt.Errorf("logger: %w", err)
	}
	defer log.Sync() //nolint:errcheck

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	tp, err := telemetry.New(ctx, "pulsar-server", cfg.OTLPEndpoint)
	if err != nil {
		log.Warn("telemetry: could not initialise — tracing disabled", zap.Error(err))
	} else {
		defer func() {
			shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := tp.Shutdown(shutCtx); err != nil {
				log.Error("telemetry: shutdown", zap.Error(err))
			}
		}()
	}

	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("database: connect: %w", err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		return fmt.Errorf("database: ping: %w", err)
	}
	log.Info("database: connected")

	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("redis: parse url: %w", err)
	}
	rdb := redis.NewClient(opts)
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis: ping: %w", err)
	}
	log.Info("redis: connected")

	jwtSvc := auth.NewService(cfg.JWTSecretKey, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)

	userRepo := userrepo.New(db)
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc, jwtSvc)

	workspaceRepo := workspacerepo.New(db)
	workspaceSvc := workspace.NewService(workspaceRepo)
	workspaceHandler := workspace.NewHandler(workspaceSvc)

	channelRepo := channelrepo.New(db)
	channelSvc := channel.NewService(channelRepo)
	channelHandler := channel.NewHandler(channelSvc)

	messageRepo := messagerepo.New(db)
	b := broker.New(rdb, log)
	defer b.Close()

	messageSvc := message.NewService(messageRepo, channelSvc, b, log)
	messageHandler := message.NewHandler(messageSvc)

	presenceSvc := presence.New(rdb, b, log)

	storageSvc := storage.New(cfg.StorageBucket, cfg.StorageEndpoint)

	deferredRouter := websocket.NewDeferredRouter(messageSvc, presenceSvc, log)
	hub := websocket.New(deferredRouter, log)
	deferredRouter.SetHub(hub)

	subscriber := websocket.NewChannelSubscriber(hub, b, log)
	deferredRouter.SetSubscriber(subscriber)

	go hub.Run(ctx)
	log.Info("websocket: hub started")

	r := chi.NewRouter()
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Recoverer)
	r.Use(corsMiddleware(cfg.CORSOrigins))

	r.Handle("/metrics", promhttp.Handler())
	r.Get("/health", healthHandler)

	r.Get("/ws", websocket.ServeWS(hub, jwtSvc, log))

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/register", userHandler.Register)
		r.Post("/auth/login", userHandler.Login)
		r.Post("/auth/refresh", userHandler.Refresh)
		r.Post("/auth/logout", userHandler.Logout)

		r.Group(func(r chi.Router) {
			r.Use(auth.Middleware(jwtSvc))

			r.Get("/users/me", userHandler.GetMe)

			r.Get("/workspaces", workspaceHandler.ListMine)
			r.Post("/workspaces", workspaceHandler.Create)
			r.Get("/workspaces/{workspaceId}", workspaceHandler.Get)
			r.Get("/workspaces/{workspaceId}/members", workspaceHandler.ListMembers)
			r.Post("/workspaces/{workspaceId}/members", workspaceHandler.InviteMember)
			r.Post("/workspaces/{workspaceId}/channels", channelHandler.Create)
			r.Get("/workspaces/{workspaceId}/channels", channelHandler.List)
			r.Get("/workspaces/{workspaceId}/search", messageHandler.Search)

			r.Post("/channels/{channelId}/upload", func(w http.ResponseWriter, r *http.Request) {
				channelID := chi.URLParam(r, "channelId")

				if err := r.ParseMultipartForm(cfg.MaxAttachmentSize); err != nil {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": "FILE_TOO_LARGE", "message": "file exceeds limit"}})
					return
				}

				file, header, err := r.FormFile("file")
				if err != nil {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": "BAD_REQUEST", "message": "missing file field"}})
					return
				}
				defer file.Close()

				ct := header.Header.Get("Content-Type")
				if ct == "" {
					ct = "application/octet-stream"
				}

				result, err := storageSvc.Upload(r.Context(), "attachments/"+channelID, header.Filename, file, ct)
				if err != nil {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)
					_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": "UPLOAD_FAILED", "message": "upload failed"}})
					return
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
					"url":          result.URL,
					"key":          result.Key,
					"filename":     header.Filename,
					"content_type": result.ContentType,
					"size_bytes":   result.SizeBytes,
				}})
			})

			r.Get("/channels/{channelId}", channelHandler.Get)
			r.Post("/channels/{channelId}/join", channelHandler.Join)
			r.Post("/channels/{channelId}/leave", channelHandler.Leave)
			r.Post("/channels/{channelId}/members", channelHandler.InviteMember)
			r.Get("/channels/{channelId}/messages", messageHandler.ListMessages)

			r.Get("/messages/{messageId}/thread", messageHandler.ListThread)
			r.Post("/messages/{messageId}/reactions", messageHandler.AddReaction)
			r.Delete("/messages/{messageId}/reactions/{emoji}", messageHandler.RemoveReaction)
		})
	})

	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	presenceSvc.Sweeper(ctx, "global")

	go func() {
		log.Info("listening", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server: listen and serve", zap.Error(err))
		}
	}()

	<-ctx.Done()
	log.Info("shutdown: signal received")

	shutCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutCtx); err != nil {
		log.Error("server: graceful shutdown", zap.Error(err))
	}
	log.Info("shutdown: complete")
	return nil
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func corsMiddleware(origins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			allowed := false
			for _, o := range origins {
				if o == "*" || o == origin {
					allowed = true
					break
				}
			}
			if allowed {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
