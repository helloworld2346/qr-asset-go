package main  
  
import (  
	"embed"  
	"io/fs"  
	"net/http"  
	"strings"  
)  
  
var webFS embed.FS  
  
func serveSPA(r interface {  
	Get(string, http.HandlerFunc)  
}) {  
	dist, err := fs.Sub(webFS, "dist")  
	if err != nil {  
		return  
	}  
	fileServer := http.FileServer(http.FS(dist))  
	r.Get("/*", func(w http.ResponseWriter, req *http.Request) {  
		p := strings.TrimPrefix(req.URL.Path, "/")  
		f, err := dist.Open(p)  
		if err == nil {  
			f.Close()  
			fileServer.ServeHTTP(w, req)  
			return  
		}  
		index, err := fs.ReadFile(dist, "index.html")  
		if err != nil {  
			http.Error(w, "frontend not found", http.StatusNotFound)  
			return  
		}  
		w.Header().Set("Content-Type", "text/html; charset=utf-8")  
		w.Write(index)  
	})  
}