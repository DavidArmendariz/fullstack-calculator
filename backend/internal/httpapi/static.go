package httpapi

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type staticHandler struct {
	root  string
	files http.Handler
}

func newStaticHandler(root string) http.Handler {
	return &staticHandler{root: root, files: http.FileServer(http.Dir(root))}
}

func (h *staticHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed("GET, HEAD")(w, r)
		return
	}
	clean := path.Clean("/" + r.URL.Path)
	if strings.Contains(clean, "/.") {
		notFound(w, r)
		return
	}
	info, err := os.Stat(filepath.Join(h.root, filepath.FromSlash(clean)))
	switch {
	case err == nil && !info.IsDir():
		if strings.HasPrefix(clean, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		h.files.ServeHTTP(w, r)
	case clean == "/" || (err != nil && path.Ext(clean) == ""):
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, filepath.Join(h.root, "index.html"))
	default:
		notFound(w, r)
	}
}
