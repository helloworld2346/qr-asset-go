package scan

import (
	"html/template"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/helloworld2346/qr-asset-go/internal/platform/assetstatus"
	dbgen "github.com/helloworld2346/qr-asset-go/internal/platform/db/gen"
)

type Handler struct{ q dbgen.Querier }

func NewHandler(q dbgen.Querier) *Handler { return &Handler{q: q} }

func (h *Handler) Register(r chi.Router) {
	r.Get("/scan/{code}", h.resolve)
}

type view struct {
	Code         string
	Name         string
	CategoryName string
	DeptName     string
	Status       string
	CreatedAt    string
}

var page = template.Must(template.New("scan").Parse(`<!doctype html>
<html lang="vi">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Tài sản {{.Code}}</title>
<style>
  body{font-family:system-ui,sans-serif;max-width:480px;margin:2rem auto;padding:0 1rem;color:#1a1a1a}
  h1{font-size:1.25rem;margin-bottom:.25rem}
  .code{color:#666;font-size:.9rem;margin-bottom:1.5rem}
  dl{display:grid;grid-template-columns:auto 1fr;gap:.5rem 1rem}
  dt{color:#666}dd{margin:0;font-weight:500}
  .status{display:inline-block;padding:.15rem .6rem;border-radius:1rem;background:#eef2ff;font-size:.85rem}
</style>
</head>
<body>
<h1>{{.Name}}</h1>
<div class="code">Mã: {{.Code}}</div>
<dl>
  <dt>Danh mục</dt><dd>{{.CategoryName}}</dd>
  <dt>Đơn vị</dt><dd>{{.DeptName}}</dd>
  <dt>Trạng thái</dt><dd><span class="status">{{.Status}}</span></dd>
  <dt>Ngày tạo</dt><dd>{{.CreatedAt}}</dd>
</dl>
<p style="color:#666;font-size:.8rem;margin-top:2rem">Đăng nhập vào hệ thống để xem đầy đủ thông tin.</p>
</body>
</html>`))

func (h *Handler) resolve(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	a, err := h.q.GetAssetByCode(r.Context(), code)
	if err != nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("<h3>Không tìm thấy tài sản</h3>"))
		return
	}
	v := view{
		Code: a.Code, Name: a.Name, Status: assetstatus.VN(a.Status),
		CreatedAt: a.CreatedAt.Format("02/01/2006"),
	}
	if c, err := h.q.GetCategoryByID(r.Context(), a.CategoryID); err == nil {
		v.CategoryName = c.Name
	}
	if d, err := h.q.GetDepartmentByID(r.Context(), a.DepartmentID); err == nil {
		v.DeptName = d.Name
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = page.Execute(w, v)
}
