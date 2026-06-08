package channel

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/vicbl/pulsar/internal/auth"
	"github.com/vicbl/pulsar/pkg/validator"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	workspaceID := chi.URLParam(r, "workspaceId")

	var req struct {
		Name        string      `json:"name"`
		Type        ChannelType `json:"type"`
		Topic       string      `json:"topic"`
		Description string      `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body")
		return
	}
	if err := validator.NotEmpty(req.Name); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "name is required")
		return
	}
	if req.Type == "" {
		req.Type = TypePublic
	}

	ch, err := h.svc.Create(CreateInput{
		WorkspaceID: workspaceID,
		Name:        req.Name,
		Type:        req.Type,
		Topic:       req.Topic,
		Description: req.Description,
		CreatedBy:   userID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "could not create channel")
		return
	}

	writeJSON(w, http.StatusCreated, toChannelDTO(ch))
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	workspaceID := chi.URLParam(r, "workspaceId")

	channels, err := h.svc.ListForWorkspace(workspaceID, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "could not list channels")
		return
	}

	dtos := make([]*channelDTO, len(channels))
	for i, ch := range channels {
		dtos[i] = toChannelDTO(ch)
	}
	writeJSON(w, http.StatusOK, dtos)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	channelID := chi.URLParam(r, "channelId")

	ch, err := h.svc.GetByID(channelID, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "channel not found")
			return
		}
		if errors.Is(err, ErrNotMember) {
			writeError(w, http.StatusForbidden, "FORBIDDEN", "not a channel member")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL", "could not load channel")
		return
	}

	writeJSON(w, http.StatusOK, toChannelDTO(ch))
}

func (h *Handler) Join(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	channelID := chi.URLParam(r, "channelId")

	if err := h.svc.Join(channelID, userID); err != nil {
		switch {
		case errors.Is(err, ErrPrivate):
			writeError(w, http.StatusForbidden, "PRIVATE_CHANNEL", "cannot self-join a private channel")
		case errors.Is(err, ErrArchived):
			writeError(w, http.StatusGone, "ARCHIVED", "channel is archived")
		case errors.Is(err, ErrAlreadyMember):
			writeError(w, http.StatusConflict, "ALREADY_MEMBER", "already a member")
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL", "could not join channel")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "joined"})
}

func (h *Handler) Leave(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	channelID := chi.URLParam(r, "channelId")

	if err := h.svc.Leave(channelID, userID); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "could not leave channel")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "left"})
}

func (h *Handler) InviteMember(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	channelID := chi.URLParam(r, "channelId")

	var req struct {
		UserID string `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body")
		return
	}

	if err := h.svc.InviteMember(channelID, userID, req.UserID); err != nil {
		switch {
		case errors.Is(err, ErrNotMember):
			writeError(w, http.StatusForbidden, "FORBIDDEN", "not a channel member")
		case errors.Is(err, ErrAlreadyMember):
			writeError(w, http.StatusConflict, "ALREADY_MEMBER", "user is already a member")
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL", "could not invite member")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "invited"})
}

type channelDTO struct {
	ID          string      `json:"id"`
	WorkspaceID string      `json:"workspace_id"`
	Name        string      `json:"name"`
	Slug        string      `json:"slug"`
	Type        ChannelType `json:"type"`
	Topic       string      `json:"topic,omitempty"`
	Description string      `json:"description,omitempty"`
	CreatedBy   string      `json:"created_by"`
	IsArchived  bool        `json:"is_archived"`
	CreatedAt   string      `json:"created_at"`
}

func toChannelDTO(ch *Channel) *channelDTO {
	return &channelDTO{
		ID:          ch.ID,
		WorkspaceID: ch.WorkspaceID,
		Name:        ch.Name,
		Slug:        ch.Slug,
		Type:        ch.Type,
		Topic:       ch.Topic,
		Description: ch.Description,
		CreatedBy:   ch.CreatedBy,
		IsArchived:  ch.IsArchived,
		CreatedAt:   ch.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

type envelope struct {
	Data  any       `json:"data"`
	Error *apiError `json:"error"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{Data: data})
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{Error: &apiError{Code: code, Message: message}})
}
