package qr

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/helloworld2346/qr-asset-go/internal/platform/assetstatus"
	dbgen "github.com/helloworld2346/qr-asset-go/internal/platform/db/gen"
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
	"github.com/skip2/go-qrcode"
)

type Handler struct {
	q       dbgen.Querier
	baseURL string
	payload string // "url" or "text"
}

func NewHandler(q dbgen.Querier, publicBaseURL, payload string) *Handler {
	if payload != "text" {
		payload = "url"
	}
	return &Handler{q: q, baseURL: strings.TrimSuffix(publicBaseURL, "/"), payload: payload}
}

func (h *Handler) Register(r chi.Router) {
	r.Get("/assets/{id}/qr.png", h.png)
}

func (h *Handler) png(w http.ResponseWriter, r *http.Request) {
	c := httpkit.ClaimsFrom(r.Context())
	if c == nil {
		httpkit.Error(w, httpkit.ErrUnauthorized)
		return
	}
	a, err := h.q.GetAssetByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpkit.Error(w, httpkit.ErrNotFound.With("ASSET_NOT_FOUND", "asset not found"))
		return
	}
	if c.Role != "admin" && a.DepartmentID != c.DepartmentID {
		httpkit.Error(w, httpkit.ErrNotFound.With("ASSET_NOT_FOUND", "asset not found"))
		return
	}

	var content string
	if h.payload == "text" {
		catName, deptName := "", ""
		if cat, err := h.q.GetCategoryByID(r.Context(), a.CategoryID); err == nil {
			catName = cat.Name
		}
		if d, err := h.q.GetDepartmentByID(r.Context(), a.DepartmentID); err == nil {
			deptName = d.Name
		}
		content = fmt.Sprintf("TS|%s|%s|%s|%s|%s",
			a.Code, sanitize(a.Name), sanitize(catName), sanitize(deptName), assetstatus.VN(a.Status))
	} else {
		content = h.baseURL + "/scan/" + a.Code
	}

	png, err := qrcode.Encode(content, qrcode.Medium, 256)
	if err != nil {
		httpkit.Error(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Disposition", `inline; filename="`+a.Code+`.png"`)
	_, _ = w.Write(png)
}

func sanitize(s string) string {
	s = strings.ReplaceAll(s, "|", "/")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}
