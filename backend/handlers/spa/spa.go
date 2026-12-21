package spa

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/webdist"
)

var dist = webdist.FS()

func serve(name string) (*web.Response, bool) {
	data, err := fs.ReadFile(dist, name)
	if err != nil {
		return nil, false
	}
	contentType := mime.TypeByExtension(path.Ext(name))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return web.Text(string(data)).WithHeader("Content-Type", contentType), true
}

// Asset serves Vite's hashed bundles, which never change under the same name.
func Asset(r *web.Request) *web.Response {
	name := path.Clean("assets/" + r.PathValue("path"))
	if !strings.HasPrefix(name, "assets/") {
		return web.Abort(http.StatusNotFound)
	}
	res, ok := serve(name)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	return res.WithHeader("Cache-Control", "public, max-age=31536000, immutable")
}

// Page serves root files (favicon) and index.html for every client-side route.
func Page(r *web.Request) *web.Response {
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if strings.HasPrefix(name, "api/") {
		return web.Abort(http.StatusNotFound)
	}
	if name != "" && name != "index.html" && path.Ext(name) != "" {
		if res, ok := serve(name); ok {
			return res.WithHeader("Cache-Control", "public, max-age=3600")
		}
		return web.Abort(http.StatusNotFound)
	}
	res, ok := serve("index.html")
	if !ok {
		return web.HTML("<!doctype html><title>Utas</title><p>Frontend belum di-build. Jalankan <code>make build-frontend</code>.</p>")
	}
	return res.WithHeader("Cache-Control", "no-cache")
}

func Health(r *web.Request) *web.Response {
	if _, err := db.SelectOne[int64](r, "select 1"); err != nil {
		return web.JSON(map[string]string{"status": "degraded"}).WithStatus(http.StatusServiceUnavailable)
	}
	return web.JSON(map[string]string{"status": "ok"})
}
