package workspace

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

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

func (h *Handler) ListMine(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())

	wss, err := h.svc.ListForUser(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "could not list workspaces")
		return
	}

	dtos := make([]*workspaceDTO, len(wss))
	for i, ws := range wss {
		dtos[i] = toWorkspaceDTO(ws)
	}
	writeJSON(w, http.StatusOK, dtos)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())

	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body")
		return
	}
	if err := validator.NotEmpty(req.Name); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "name is required")
		return
	}

	ws, err := h.svc.Create(CreateInput{Name: req.Name, OwnerID: userID})
	if err != nil {
		if errors.Is(err, ErrSlugTaken) {
			writeError(w, http.StatusConflict, "SLUG_TAKEN", "workspace name already taken")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL", "could not create workspace")
		return
	}

	writeJSON(w, http.StatusCreated, toWorkspaceDTO(ws))
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	workspaceID := chi.URLParam(r, "workspaceId")

	ws, err := h.svc.GetByID(workspaceID, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "workspace not found")
			return
		}
		if errors.Is(err, ErrNotMember) {
			writeError(w, http.StatusForbidden, "FORBIDDEN", "not a workspace member")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL", "could not load workspace")
		return
	}

	writeJSON(w, http.StatusOK, toWorkspaceDTO(ws))
}

func (h *Handler) ListMembers(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	workspaceID := chi.URLParam(r, "workspaceId")

	limit := queryInt(r, "limit", 50)
	offset := queryInt(r, "offset", 0)

	members, err := h.svc.ListMembers(workspaceID, userID, limit, offset)
	if err != nil {
		if errors.Is(err, ErrNotMember) {
			writeError(w, http.StatusForbidden, "FORBIDDEN", "not a workspace member")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL", "could not list members")
		return
	}

	writeJSON(w, http.StatusOK, members)
}

func (h *Handler) InviteMember(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	workspaceID := chi.URLParam(r, "workspaceId")

	var req struct {
		UserID string `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body")
		return
	}

	if err := h.svc.InviteMember(workspaceID, userID, req.UserID); err != nil {
		if errors.Is(err, ErrNotMember) {
			writeError(w, http.StatusForbidden, "FORBIDDEN", "not a workspace member")
			return
		}
		if errors.Is(err, ErrAlreadyMember) {
			writeError(w, http.StatusConflict, "ALREADY_MEMBER", "user is already a member")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL", "could not invite member")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "invited"})
}

type workspaceDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	OwnerID   string `json:"owner_id"`
	Plan      Plan   `json:"plan"`
	CreatedAt string `json:"created_at"`
}

func toWorkspaceDTO(ws *Workspace) *workspaceDTO {
	return &workspaceDTO{
		ID:        ws.ID,
		Name:      ws.Name,
		Slug:      ws.Slug,
		OwnerID:   ws.OwnerID,
		Plan:      ws.Plan,
		CreatedAt: ws.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

func queryInt(r *http.Request, key string, def int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return def
	}
	return n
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
