package asset

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
)

type Handler struct{ svc *Service }

func NewHandler(s *Service) *Handler { return &Handler{svc: s} }

func (h *Handler) RegisterRead(r chi.Router) {
	r.Get("/assets", h.list)
	r.Get("/assets/lookup/{code}", h.getByCode)
	r.Get("/assets/{id}", h.get)
	r.Get("/assets/{id}/history", h.history)
	r.Post("/assets/mark-printed", h.markPrinted)
}

func (h *Handler) RegisterWrite(r chi.Router) {
	r.Post("/assets", h.create)
	r.Put("/assets/{id}", h.update)
	r.Put("/assets/{id}/status", h.changeStatus)
	r.Delete("/assets/{id}", h.delete)
}

func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		httpkit.Error(w, httpkit.ErrBadRequest.With("BAD_JSON", "invalid JSON body"))
		return false
	}
	return true
}

func claims(w http.ResponseWriter, r *http.Request) (httpkit.Claims, bool) {
	c := httpkit.ClaimsFrom(r.Context())
	if c == nil {
		httpkit.Error(w, httpkit.ErrUnauthorized)
		return httpkit.Claims{}, false
	}
	return *c, true
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	c, ok := claims(w, r)
	if !ok {
		return
	}
	var in AssetInput
	if !decodeBody(w, r, &in) {
		return
	}
	res, err := h.svc.Create(r.Context(), c, in)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusCreated, res)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	c, ok := claims(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("size"))
	res, err := h.svc.List(r.Context(), c, ListFilter{
		DepartmentID: q.Get("department_id"),
		CategoryID:   q.Get("category_id"),
		Status:       q.Get("status"),
		Search:       q.Get("q"),
		Page:         page, Size: size,
	})
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	c, ok := claims(w, r)
	if !ok {
		return
	}
	res, err := h.svc.Get(r.Context(), c, chi.URLParam(r, "id"))
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) markPrinted(w http.ResponseWriter, r *http.Request) {
	c, ok := claims(w, r)
	if !ok {
		return
	}
	var in struct {
		IDs []string `json:"ids"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	n, err := h.svc.MarkPrinted(r.Context(), c, in.IDs)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, map[string]int{"marked": n})
}

func (h *Handler) getByCode(w http.ResponseWriter, r *http.Request) {
	c, ok := claims(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetByCode(r.Context(), c, chi.URLParam(r, "code"))
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) history(w http.ResponseWriter, r *http.Request) {
	c, ok := claims(w, r)
	if !ok {
		return
	}
	res, err := h.svc.History(r.Context(), c, chi.URLParam(r, "id"))
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	c, ok := claims(w, r)
	if !ok {
		return
	}
	var in AssetUpdateInput
	if !decodeBody(w, r, &in) {
		return
	}
	res, err := h.svc.Update(r.Context(), c, chi.URLParam(r, "id"), in)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) changeStatus(w http.ResponseWriter, r *http.Request) {
	c, ok := claims(w, r)
	if !ok {
		return
	}
	var in StatusChangeInput
	if !decodeBody(w, r, &in) {
		return
	}
	res, err := h.svc.ChangeStatus(r.Context(), c, chi.URLParam(r, "id"), in)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	c, ok := claims(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(r.Context(), c, chi.URLParam(r, "id")); err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}
