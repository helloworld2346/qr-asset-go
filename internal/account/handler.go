package account

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterUser(r chi.Router) {
	r.Get("/accounts/me", h.me)
}

func (h *Handler) RegisterAdmin(r chi.Router) {
	r.Get("/accounts", h.list)
	r.Get("/accounts/{id}", h.getByID)
	r.Post("/accounts", h.create)
	r.Post("/accounts/{id}/lock", h.lock)
	r.Post("/accounts/{id}/unlock", h.unlock)
	r.Post("/accounts/{id}/reset-password", h.resetPassword)
	r.Put("/accounts/{id}", h.update)
	r.Delete("/accounts/{id}", h.delete)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	claims := httpkit.ClaimsFrom(r.Context())
	if claims == nil {
		httpkit.Error(w, httpkit.ErrUnauthorized)
		return
	}
	res, err := h.svc.GetByID(r.Context(), claims.UserID)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	q := r.URL.Query().Get("q")
	res, err := h.svc.List(r.Context(), page, size, q)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.GetByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in CreateInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpkit.Error(w, httpkit.ErrBadRequest)
		return
	}
	res, err := h.svc.Create(r.Context(), in)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusCreated, res)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	var in UpdateInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpkit.Error(w, httpkit.ErrBadRequest)
		return
	}
	res, err := h.svc.Update(r.Context(), chi.URLParam(r, "id"), in)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) lock(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Lock(r.Context(), chi.URLParam(r, "id"), true); err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, map[string]string{"message": "account locked"})
}

func (h *Handler) unlock(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Lock(r.Context(), chi.URLParam(r, "id"), false); err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, map[string]string{"message": "account unlocked"})
}

func (h *Handler) resetPassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		NewPassword string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpkit.Error(w, httpkit.ErrBadRequest)
		return
	}
	if err := h.svc.ResetPassword(r.Context(), chi.URLParam(r, "id"), in.NewPassword); err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, map[string]string{"message": "password reset"})
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, map[string]string{"message": "account deleted"})
}
