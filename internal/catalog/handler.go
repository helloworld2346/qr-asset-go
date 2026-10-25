package catalog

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

func (h *Handler) RegisterRead(r chi.Router) {  
	r.Get("/attributes", h.listAttributes)  
  
	r.Get("/categories", h.listCategories)  
	r.Get("/categories/{id}", h.getCategory)  
}  
  
func (h *Handler) RegisterAdmin(r chi.Router) {  
	r.Post("/attributes", h.createAttribute)  
	r.Delete("/attributes/{id}", h.deleteAttribute)  
  
	r.Post("/categories", h.createCategory)  
	r.Put("/categories/{id}", h.updateCategory)  
	r.Delete("/categories/{id}", h.deleteCategory)  
  
	r.Post("/categories/{id}/attributes", h.assignAttribute)  
	r.Delete("/categories/{id}/attributes/{attributeId}", h.removeAttribute)  
}

func queryPageSize(r *http.Request) (int, int) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	return page, size
}

func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		httpkit.Error(w, httpkit.ErrBadRequest)
		return false
	}
	return true
}

func (h *Handler) listAttributes(w http.ResponseWriter, r *http.Request) {
	page, size := queryPageSize(r)
	q := r.URL.Query().Get("q")
	res, err := h.svc.ListAttributes(r.Context(), page, size, q)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) createAttribute(w http.ResponseWriter, r *http.Request) {
	var in AttributeInput
	if !decodeBody(w, r, &in) {
		return
	}
	res, err := h.svc.CreateAttribute(r.Context(), in)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusCreated, res)
}

func (h *Handler) deleteAttribute(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.DeleteAttribute(r.Context(), chi.URLParam(r, "id")); err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, map[string]string{"message": "attribute deleted"})
}

func (h *Handler) listCategories(w http.ResponseWriter, r *http.Request) {
	page, size := queryPageSize(r)
	q := r.URL.Query().Get("q")
	res, err := h.svc.ListCategories(r.Context(), page, size, q)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) createCategory(w http.ResponseWriter, r *http.Request) {
	var in CategoryInput
	if !decodeBody(w, r, &in) {
		return
	}
	res, err := h.svc.CreateCategory(r.Context(), in)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusCreated, res)
}

func (h *Handler) getCategory(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.GetCategoryDetail(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) updateCategory(w http.ResponseWriter, r *http.Request) {
	var in CategoryInput
	if !decodeBody(w, r, &in) {
		return
	}
	res, err := h.svc.UpdateCategory(r.Context(), chi.URLParam(r, "id"), in)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) deleteCategory(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.DeleteCategory(r.Context(), chi.URLParam(r, "id")); err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, map[string]string{"message": "category deleted"})
}

func (h *Handler) assignAttribute(w http.ResponseWriter, r *http.Request) {
	var in AssignAttributeInput
	if !decodeBody(w, r, &in) {
		return
	}
	res, err := h.svc.AssignAttribute(r.Context(), chi.URLParam(r, "id"), in)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) removeAttribute(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.RemoveAttribute(r.Context(),
		chi.URLParam(r, "id"), chi.URLParam(r, "attributeId"))
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}
