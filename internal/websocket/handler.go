package websocket

import (
	"net/http"

	gorilla "github.com/gorilla/websocket"
	"go.uber.org/zap"

	"github.com/vicbl/pulsar/internal/auth"
)

var upgrader = gorilla.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	// Allow all origins for now; tighten in production via CORS middleware.
	CheckOrigin: func(r *http.Request) bool { return true },
}

func ServeWS(hub *Hub, jwtSvc *auth.Service, log *zap.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("token")
		if token == "" {
			http.Error(w, `{"error":{"code":"UNAUTHORIZED","message":"missing token"}}`,
				http.StatusUnauthorized)
			return
		}

		claims, err := jwtSvc.Validate(token)
		if err != nil {
			http.Error(w, `{"error":{"code":"UNAUTHORIZED","message":"invalid token"}}`,
				http.StatusUnauthorized)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Warn("ws: upgrade failed", zap.Error(err))
			return
		}

		ctx := auth.ContextWithUserID(r.Context(), claims.UserID)
		client := NewClient(conn, claims.UserID, hub, log)

		log.Info("ws: upgraded connection",
			zap.String("user_id", claims.UserID),
			zap.String("client_id", client.id),
		)

		client.Run(ctx)
	}
}
