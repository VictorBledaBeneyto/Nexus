package user

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/vicbl/pulsar/internal/auth"
	"github.com/vicbl/pulsar/pkg/validator"
)

type Handler struct {
	svc    *Service
	jwtSvc *auth.Service
}

func NewHandler(svc *Service, jwtSvc *auth.Service) *Handler {
	return &Handler{svc: svc, jwtSvc: jwtSvc}
}

type registerRequest struct {
	Email       string `json:"email"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
}

type authResponse struct {
	User         *userDTO `json:"user"`
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body")
		return
	}

	if err := validateRegister(req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", err.Error())
		return
	}

	u, err := h.svc.Register(RegisterInput{
		Email:       req.Email,
		Username:    req.Username,
		DisplayName: req.DisplayName,
		Password:    req.Password,
	})
	if err != nil {
		if errors.Is(err, ErrEmailTaken) {
			writeError(w, http.StatusConflict, "EMAIL_TAKEN", "email already registered")
			return
		}
		if errors.Is(err, ErrUsernameTaken) {
			writeError(w, http.StatusConflict, "USERNAME_TAKEN", "username already taken")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL", "registration failed")
		return
	}

	accessToken, _ := h.jwtSvc.GenerateAccessToken(u.ID)
	refreshToken, _ := h.jwtSvc.GenerateRefreshToken(u.ID)

	writeJSON(w, http.StatusCreated, authResponse{
		User:         toDTO(u),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body")
		return
	}

	u, err := h.svc.Authenticate(req.Email, req.Password)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			writeError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid email or password")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL", "authentication failed")
		return
	}

	accessToken, _ := h.jwtSvc.GenerateAccessToken(u.ID)
	refreshToken, _ := h.jwtSvc.GenerateRefreshToken(u.ID)

	writeJSON(w, http.StatusOK, authResponse{
		User:         toDTO(u),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body")
		return
	}

	claims, err := h.jwtSvc.Validate(req.RefreshToken)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "INVALID_TOKEN", "invalid or expired refresh token")
		return
	}

	accessToken, err := h.jwtSvc.GenerateAccessToken(claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "could not generate token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"access_token": accessToken})
}

// Logout acknowledges the request; token blacklisting (Redis SET with TTL = refresh expiry) is not yet implemented.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "logged out"})
}

func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "not authenticated")
		return
	}

	u, err := h.svc.GetByID(userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "user not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL", "could not load user")
		return
	}

	writeJSON(w, http.StatusOK, toDTO(u))
}

type userDTO struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	AvatarURL   string `json:"avatar_url,omitempty"`
}

func toDTO(u *User) *userDTO {
	return &userDTO{
		ID:          u.ID,
		Email:       u.Email,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		AvatarURL:   u.AvatarURL,
	}
}

func validateRegister(req registerRequest) error {
	if err := validator.NotEmpty(req.Email); err != nil {
		return errors.New("email is required")
	}
	if err := validator.Email(req.Email); err != nil {
		return err
	}
	if err := validator.NotEmpty(req.Username); err != nil {
		return errors.New("username is required")
	}
	if err := validator.Password(req.Password); err != nil {
		return err
	}
	return nil
}

type envelope struct {
	Data  any    `json:"data"`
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
