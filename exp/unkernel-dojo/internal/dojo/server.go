package dojo

import (
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Isolation are the headers that make the page cross-origin isolated, which
// unkernel needs for SharedArrayBuffer. Every response carries them.
var Isolation = map[string]string{
	"Cross-Origin-Opener-Policy":   "same-origin",
	"Cross-Origin-Embedder-Policy": "require-corp",
	"Cross-Origin-Resource-Policy": "same-origin",
}

var contentTypes = map[string]string{
	".html": "text/html; charset=utf-8",
	".css":  "text/css; charset=utf-8",
	".js":   "text/javascript; charset=utf-8",
	".mjs":  "text/javascript; charset=utf-8",
	".json": "application/json; charset=utf-8",
	".wasm": "application/wasm",
	".txt":  "text/plain; charset=utf-8",
	".md":   "text/markdown; charset=utf-8",
}

// Server serves the dojo page, its katas, and staging/. Files answer HTTP
// Range (the guest image is read on demand). Wisp, if set, handles /wisp/.
type Server struct {
	Paths    Paths
	Fallback string       // the kata the menu opens when the URL has no ?kata=
	Wisp     http.Handler // the guest network proxy, or nil
}

func (s *Server) mounts() [][2]string {
	return [][2]string{
		{"/web/", filepath.Join(s.Paths.Dojo, "web")},
		{"/katas/", s.Paths.Katas},
		{"/bin/", filepath.Join(s.Paths.Staging, "bin")},
		{"/distros/", filepath.Join(s.Paths.Staging, "distros")},
		{"/vendor/", filepath.Join(s.Paths.Staging, "vendor")},
		{"/licenses/", filepath.Join(s.Paths.Staging, "licenses")},
	}
}

func (s *Server) resolve(urlPath string) string {
	if strings.ContainsRune(urlPath, 0) {
		return ""
	}
	switch urlPath {
	case "/", "/index.html":
		return filepath.Join(s.Paths.Dojo, "index.html")
	case "/ghostty-vt.wasm":
		return filepath.Join(s.Paths.Staging, "vendor", "ghostty", "ghostty-vt.wasm")
	}
	for _, m := range s.mounts() {
		if rel, ok := strings.CutPrefix(urlPath, m[0]); ok {
			return within(m[1], rel)
		}
	}
	return ""
}

// within joins rel onto dir, or returns "" if the result would leave dir.
func within(dir, rel string) string {
	full := filepath.Join(dir, filepath.FromSlash(path.Clean("/"+rel)))
	if full == dir || strings.HasPrefix(full, dir+string(filepath.Separator)) {
		return full
	}
	return ""
}

func plain(w http.ResponseWriter, r *http.Request, status int, text string) {
	h := w.Header()
	h.Set("Content-Type", "text/plain; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte(text))
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	for k, v := range Isolation {
		w.Header().Set(k, v)
	}
	if s.Wisp != nil && (r.URL.Path == "/wisp" || r.URL.Path == "/wisp/") {
		s.Wisp.ServeHTTP(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		plain(w, r, http.StatusMethodNotAllowed, "Method not allowed\n")
		return
	}
	if r.URL.Path == "/katas.json" {
		katas, err := s.Paths.LoadKatas(nil)
		if err != nil {
			plain(w, r, http.StatusInternalServerError, err.Error()+"\n")
			return
		}
		body, err := Manifest(s.Fallback, katas, nil)
		if err != nil {
			plain(w, r, http.StatusInternalServerError, err.Error()+"\n")
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		if r.Method != http.MethodHead {
			_, _ = w.Write(body)
		}
		return
	}
	file := s.resolve(r.URL.Path)
	f, err := os.Open(file)
	if file == "" || err != nil {
		plain(w, r, http.StatusNotFound, "Not found\n")
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		plain(w, r, http.StatusNotFound, "Not found\n")
		return
	}
	ext := strings.ToLower(filepath.Ext(file))
	h := w.Header()
	if t, ok := contentTypes[ext]; ok {
		h.Set("Content-Type", t)
	} else {
		h.Set("Content-Type", "application/octet-stream")
	}
	switch ext {
	case ".html", ".json", ".mjs", ".css":
		if !strings.HasPrefix(file, s.Paths.Staging+string(filepath.Separator)) {
			h.Set("Cache-Control", "no-cache")
			break
		}
		fallthrough
	default:
		h.Set("Cache-Control", "public, max-age=3600")
	}
	h.Set("X-Content-Type-Options", "nosniff")
	// ServeContent answers Range (206, or 416 with bytes */size) and HEAD.
	http.ServeContent(w, r, "", st.ModTime(), f)
}

// Start serves s on addr (host:port; port 0 picks one) in the background. It
// returns the base URL, ending in "/", and a function that stops the server.
func (s *Server) Start(addr string) (string, func(), error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", nil, err
	}
	srv := &http.Server{Handler: s}
	go func() { _ = srv.Serve(ln) }()
	return "http://" + ln.Addr().String() + "/", func() { _ = srv.Close() }, nil
}
