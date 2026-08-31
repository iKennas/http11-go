package http11

import (
	"mime"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// StaticDir serves files from root at URL prefix.
func StaticDir(root, prefix string) HandlerFunc {
	root = filepath.Clean(root)
	prefix = strings.TrimSuffix(prefix, "/")
	return func(rw *ResponseWriter, req *Request) {
		if req.Method != "GET" && req.Method != "HEAD" {
			rw.WriteHeader(405)
			rw.Write([]byte("405 Method Not Allowed\n"))
			return
		}
		rel := strings.TrimPrefix(req.Path, prefix)
		rel = strings.TrimPrefix(rel, "/")
		if rel == "" {
			rel = "index.html"
		}
		rel = path.Clean("/" + rel)
		if strings.HasPrefix(rel, "/..") {
			rw.WriteHeader(403)
			rw.Write([]byte("403 Forbidden\n"))
			return
		}
		full := filepath.Join(root, rel)
		if !strings.HasPrefix(filepath.Clean(full), root) {
			rw.WriteHeader(403)
			rw.Write([]byte("403 Forbidden\n"))
			return
		}
		info, err := os.Stat(full)
		if err != nil || info.IsDir() {
			rw.WriteHeader(404)
			rw.Write([]byte("404 Not Found\n"))
			return
		}
		data, err := os.ReadFile(full)
		if err != nil {
			rw.WriteHeader(500)
			rw.Write([]byte("500 Internal Server Error\n"))
			return
		}
		ct := mime.TypeByExtension(filepath.Ext(full))
		if ct == "" {
			ct = "application/octet-stream"
		}
		rw.Header()["content-type"] = ct
		rw.WriteHeader(200)
		if req.Method != "HEAD" {
			rw.Write(data)
		}
	}
}
