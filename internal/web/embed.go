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
		req.URL.Path = "/"  
		fileServer.ServeHTTP(w, req)  
	})  
}