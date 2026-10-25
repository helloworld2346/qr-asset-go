package inventory

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
)

type Handler struct{ svc *Service }

func NewHandler(s *Service) *Handler { return &Handler{svc: s} }

func (h *Handler) Register(r chi.Router) {
	r.Post("/inventory/sessions", h.createSession)
	r.Get("/inventory/sessions", h.listSessions)
	r.Get("/inventory/sessions/{id}", h.getSession)
	r.Post("/inventory/sessions/{id}/close", h.closeSession)
	r.Post("/inventory/sessions/{id}/scan", h.scan)
	r.Get("/inventory/sessions/{id}/scans", h.listScans)
	r.Get("/inventory/sessions/{id}/report", h.report)
}

func claims(w http.ResponseWriter, r *http.Request) (httpkit.Claims, bool) {
	c := httpkit.ClaimsFrom(r.Context())
	if c == nil {
		httpkit.Error(w, httpkit.ErrUnauthorized)
		return httpkit.Claims{}, false
	}
	return *c, true
}

func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		httpkit.Error(w, httpkit.ErrBadRequest.With("BAD_JSON", "invalid JSON body"))
		return false
	}
	return true
}

func (h *Handler) createSession(w http.ResponseWriter, r *http.Request) {
	c, ok := claims(w, r)
	if !ok {
		return
	}
	var in SessionInput
	if !decodeBody(w, r, &in) {
		return
	}
	res, err := h.svc.CreateSession(r.Context(), c, in)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusCreated, res)
}

func (h *Handler) listSessions(w http.ResponseWriter, r *http.Request) {
	c, ok := claims(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("size"))
	res, err := h.svc.ListSessions(r.Context(), c, q.Get("scope_type"), q.Get("scope_id"), q.Get("q"), page, size)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) getSession(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.GetSession(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) closeSession(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.CloseSession(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) scan(w http.ResponseWriter, r *http.Request) {
	c, ok := claims(w, r)
	if !ok {
		return
	}
	var in ScanInput
	if !decodeBody(w, r, &in) {
		return
	}
	res, err := h.svc.Scan(r.Context(), c, chi.URLParam(r, "id"), in)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusCreated, res)
}

func (h *Handler) listScans(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.ListScans(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}

func (h *Handler) report(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Report(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	httpkit.JSON(w, http.StatusOK, res)
}
