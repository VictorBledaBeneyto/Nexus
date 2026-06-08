package message

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/vicbl/pulsar/internal/auth"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// ListMessages handles GET /api/v1/channels/:channelId/messages.
// Supports cursor-based pagination via ?cursor_id=&cursor_ts= query params.
func (h *Handler) ListMessages(w http.ResponseWriter, r *http.Request) {
	channelID := chi.URLParam(r, "channelId")

	var cursor *Cursor
	if id := r.URL.Query().Get("cursor_id"); id != "" {
		ts := r.URL.Query().Get("cursor_ts")
		t, err := time.Parse(time.RFC3339Nano, ts)
		if err == nil {
			cursor = &Cursor{LastID: id, LastCreatedAt: t}
		}
	}

	msgs, err := h.svc.ListByChannel(channelID, cursor, pageLimit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "could not list messages")
		return
	}

	dtos := make([]*messageDTO, len(msgs))
	for i, m := range msgs {
		dtos[i] = toMessageDTO(m)
	}

	var nextCursor *cursorDTO
	if len(msgs) == pageLimit {
		last := msgs[len(msgs)-1]
		nextCursor = &cursorDTO{
			ID:        last.ID,
			CreatedAt: last.CreatedAt.Format(time.RFC3339Nano),
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"messages":    dtos,
		"next_cursor": nextCursor,
	})
}

func (h *Handler) ListThread(w http.ResponseWriter, r *http.Request) {
	messageID := chi.URLParam(r, "messageId")

	msgs, err := h.svc.ListThreadReplies(messageID, nil, pageLimit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "could not list thread")
		return
	}

	dtos := make([]*messageDTO, len(msgs))
	for i, m := range msgs {
		dtos[i] = toMessageDTO(m)
	}
	writeJSON(w, http.StatusOK, dtos)
}

func (h *Handler) AddReaction(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	messageID := chi.URLParam(r, "messageId")

	var req struct {
		Emoji string `json:"emoji"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body")
		return
	}

	if err := h.svc.AddReaction(r.Context(), messageID, userID, req.Emoji, ""); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			writeError(w, http.StatusNotFound, "NOT_FOUND", "message not found")
		case errors.Is(err, ErrReactionExists):
			writeError(w, http.StatusConflict, "REACTION_EXISTS", "reaction already added")
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL", "could not add reaction")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "added"})
}

func (h *Handler) RemoveReaction(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	messageID := chi.URLParam(r, "messageId")
	emoji := chi.URLParam(r, "emoji")

	if err := h.svc.RemoveReaction(r.Context(), messageID, userID, emoji, ""); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			writeError(w, http.StatusNotFound, "NOT_FOUND", "message not found")
		case errors.Is(err, ErrReactionNotFound):
			writeError(w, http.StatusNotFound, "REACTION_NOT_FOUND", "reaction not found")
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL", "could not remove reaction")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "removed"})
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	workspaceID := chi.URLParam(r, "workspaceId")
	q := r.URL.Query().Get("q")
	channelID := r.URL.Query().Get("channel")
	from := r.URL.Query().Get("from")

	var before time.Time
	if bs := r.URL.Query().Get("before"); bs != "" {
		if t, err := time.Parse(time.RFC3339, bs); err == nil {
			before = t
		}
	}

	msgs, err := h.svc.Search(workspaceID, q, channelID, from, before, pageLimit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "search failed")
		return
	}

	dtos := make([]*messageDTO, len(msgs))
	for i, m := range msgs {
		dtos[i] = toMessageDTO(m)
	}
	writeJSON(w, http.StatusOK, dtos)
}

type messageDTO struct {
	ID             string  `json:"id"`
	ChannelID      string  `json:"channel_id"`
	UserID         string  `json:"user_id"`
	Content        string  `json:"content"`
	ThreadParentID *string `json:"thread_parent_id,omitempty"`
	IsEdited       bool    `json:"is_edited"`
	EditedAt       *string `json:"edited_at,omitempty"`
	CreatedAt      string  `json:"created_at"`
}

type cursorDTO struct {
	ID        string `json:"id"`
	CreatedAt string `json:"created_at"`
}

func toMessageDTO(m *Message) *messageDTO {
	dto := &messageDTO{
		ID:             m.ID,
		ChannelID:      m.ChannelID,
		UserID:         m.UserID,
		Content:        m.Content,
		ThreadParentID: m.ThreadParentID,
		IsEdited:       m.IsEdited,
		CreatedAt:      m.CreatedAt.Format(time.RFC3339),
	}
	if m.EditedAt != nil {
		s := m.EditedAt.Format(time.RFC3339)
		dto.EditedAt = &s
	}
	return dto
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
