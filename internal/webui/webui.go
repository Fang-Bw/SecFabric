// Package webui serves the frontend embedded in the standalone binary.
package webui

import (
	"bytes"
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

//go:embed dist
var files embed.FS
var zeroTime time.Time

func Handler() http.Handler {
	root, _ := fs.Sub(files, "dist")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if (r.Method != http.MethodGet && r.Method != http.MethodHead) || Reserved(r.URL.Path) {
			http.NotFound(w, r)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" || name == "." {
			name = "index.html"
		}
		data, err := fs.ReadFile(root, name)
		if err != nil {
			if strings.HasPrefix(name, "assets/") || path.Ext(name) != "" {
				http.NotFound(w, r)
				return
			}
			name = "index.html"
			data, err = fs.ReadFile(root, name)
		}
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=3600")
		if strings.HasPrefix(name, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		if name == "index.html" {
			w.Header().Set("Cache-Control", "no-store")
		}
		http.ServeContent(w, r, name, zeroTime, bytes.NewReader(data))
	})
}

// Reserved prevents raw or normalized API paths from being served as SPA pages.
func Reserved(p string) bool {
	return reservedPrefix(p) || reservedPrefix(path.Clean(p))
}
func reservedPrefix(p string) bool {
	p = strings.ToLower(p)
	for _, prefix := range []string{"/api", "/oapi", "/healthz", "/readyz"} {
		if p == prefix || strings.HasPrefix(p, prefix+"/") {
			return true
		}
	}
	return false
}
