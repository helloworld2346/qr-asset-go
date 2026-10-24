package qr

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/helloworld2346/qr-asset-go/internal/platform/db/gen"
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
	"github.com/skip2/go-qrcode"
)

type Handler struct {
	q       dbgen.Querier
	baseURL string
	payload string // "url" or "text"
}

// NewHandler: payload = "url" → QR chứa link /scan/{code} (cần điện thoại vào
// được server); payload = "text" → QR chứa thông tin cơ bản xem được offline.
func NewHandler(q dbgen.Querier, publicBaseURL, payload string) *Handler {
	if payload != "text" {
		payload = "url"
	}
	return &Handler{q: q, baseURL: strings.TrimSuffix(publicBaseURL, "/"), payload: payload}
}

// Register mounts QR routes — requires auth.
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

	_ = h.q.MarkAssetPrinted(r.Context(), a.ID)

	var content string
	if h.payload == "text" {
		catName, deptName := "", ""
		if cat, err := h.q.GetCategoryByID(r.Context(), a.CategoryID); err == nil {
			catName = cat.Name
		}
		if d, err := h.q.GetDepartmentByID(r.Context(), a.DepartmentID); err == nil {
			deptName = d.Name
		}
		// code ở vị trí 2 để frontend tách khi quét trong hệ thống
		content = fmt.Sprintf("TS|%s|%s|%s|%s|%s",
			a.Code, sanitize(a.Name), sanitize(catName), sanitize(deptName), a.Status)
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

// sanitize bỏ dấu | và xuống dòng khỏi tên để format TS|... không bị vỡ
func sanitize(s string) string {
	s = strings.ReplaceAll(s, "|", "/")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}
