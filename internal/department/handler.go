package department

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

// RegisterAdmin — đặt trong nhóm RequireRole("admin").
func (h *Handler) RegisterAdmin(r chi.Router) {
	r.Get("/departments", h.list)
	r.Post("/departments", h.create)
	r.Get("/departments/{id}", h.getByID)
	r.Put("/departments/{id}", h.update)
	r.Delete("/departments/{id}", h.delete)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	res, err := h.svc.List(r.Context(), page, size)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in UpsertInput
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

func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.GetByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	var in UpsertInput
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

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, map[string]string{"message": "department deleted"})
}
