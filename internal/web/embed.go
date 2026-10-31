package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed dist
var embedded embed.FS

// Register mount static FE (SPA) với fallback về index.html.
// Đăng ký SAU mọi route /api/v1 và /scan/{code} để chi ưu tiên route cụ thể.
func Register(r interface {
	NotFound(http.HandlerFunc)
}) {
	dist, err := fs.Sub(embedded, "dist")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(dist))
	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		p := strings.TrimPrefix(path.Clean("/"+req.URL.Path), "/")
		if p == "" || p == "." {
			p = "index.html"
		}
		if f, err := dist.Open(p); err == nil {
			f.Close()
			fileServer.ServeHTTP(w, req)
			return
		}
		// SPA fallback: mọi đường không khớp trả index.html
		req.URL.Path = "/"
		fileServer.ServeHTTP(w, req)
	})
}
