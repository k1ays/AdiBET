package handlers

import (
	"net/http"

	userv1 "github.com/abuka13/adibet/gen/proto/user/v1"
	"github.com/abuka13/adibet/internal/shared/httputil"
)

type AuthHandler struct {
	users userv1.UserServiceClient
}

func NewAuth(users userv1.UserServiceClient) *AuthHandler {
	return &AuthHandler{users: users}
}

type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type authResponseDTO struct {
	AccessToken  string     `json:"access_token"`
	RefreshToken string     `json:"refresh_token"`
	Profile      profileDTO `json:"profile"`
}

type profileDTO struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}

func toAuthResponse(r *userv1.AuthResponse) authResponseDTO {
	return authResponseDTO{
		AccessToken:  r.AccessToken,
		RefreshToken: r.RefreshToken,
		Profile:      toProfile(r.Profile),
	}
}

func toProfile(p *userv1.Profile) profileDTO {
	if p == nil {
		return profileDTO{}
	}
	return profileDTO{
		ID: p.Id, Username: p.Username, Email: p.Email,
		Role: p.Role, CreatedAt: p.CreatedAt.AsTime().Format("2006-01-02T15:04:05Z"),
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := httputil.ReadJSON(r, &req); err != nil {
		httputil.WriteError(w, err)
		return
	}
	resp, err := h.users.Register(r.Context(), &userv1.RegisterRequest{
		Username: req.Username, Email: req.Email, Password: req.Password,
	})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, toAuthResponse(resp))
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httputil.ReadJSON(r, &req); err != nil {
		httputil.WriteError(w, err)
		return
	}
	resp, err := h.users.Login(r.Context(), &userv1.LoginRequest{Email: req.Email, Password: req.Password})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	httputil.WriteJSON(w, http.StatusOK, toAuthResponse(resp))
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := httputil.ReadJSON(r, &req); err != nil {
		httputil.WriteError(w, err)
		return
	}
	resp, err := h.users.RefreshToken(r.Context(), &userv1.RefreshTokenRequest{RefreshToken: req.RefreshToken})
	if err != nil {
		httputil.WriteError(w, mapGRPCError(err))
		return
	}
	httputil.WriteJSON(w, http.StatusOK, toAuthResponse(resp))
}
