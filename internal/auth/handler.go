package auth

import (
	"encoding/json"
	"net/http"

	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterPublic(r interface {
	Post(string, http.HandlerFunc)
}) {
	r.Post("/auth/login", h.login)
	r.Post("/auth/refresh", h.refresh)
	r.Post("/auth/logout", h.logout)
	r.Post("/auth/introspect", h.introspect)
}

func (h *Handler) RegisterProtected(r interface {
	Put(string, http.HandlerFunc)
}) {
	r.Put("/auth/change-password", h.changePassword)
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		httpkit.Error(w, httpkit.ErrBadRequest)
		return false
	}
	return true
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in LoginInput
	if !decode(w, r, &in) {
		return
	}
	pair, err := h.svc.Login(r.Context(), in)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, pair)
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	var in RefreshInput
	if !decode(w, r, &in) {
		return
	}
	pair, err := h.svc.Refresh(r.Context(), in)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, pair)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	var in TokenInput
	if !decode(w, r, &in) {
		return
	}
	if err := h.svc.Logout(r.Context(), in); err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}

func (h *Handler) introspect(w http.ResponseWriter, r *http.Request) {
	var in TokenInput
	if !decode(w, r, &in) {
		return
	}
	httpkit.JSON(w, http.StatusOK, h.svc.Introspect(r.Context(), in))
}

func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) {
	claims := httpkit.ClaimsFrom(r.Context())
	if claims == nil {
		httpkit.Error(w, httpkit.ErrUnauthorized)
		return
	}
	var in ChangePasswordInput
	if !decode(w, r, &in) {
		return
	}
	if err := h.svc.ChangePassword(r.Context(), claims.UserID, in); err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, map[string]string{"message": "password changed"})
}
