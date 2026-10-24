package stats

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(r chi.Router) {
	r.Get("/stats/dashboard", h.dashboard)
}

func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) {
	c := httpkit.ClaimsFrom(r.Context())
	if c == nil {
		httpkit.Error(w, httpkit.ErrUnauthorized)
		return
	}
	resp, err := h.svc.Dashboard(r.Context(), c)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, resp)
}
