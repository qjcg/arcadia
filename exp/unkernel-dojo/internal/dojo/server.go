package dojo

import (
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Isolation are the headers that make the page cross-origin isolated, which
// unkernel needs for SharedArrayBuffer. Every response carries them.
var Isolation = map[string]string{
	"Cross-Origin-Opener-Policy":   "same-origin",
	"Cross-Origin-Embedder-Policy": "require-corp",
	"Cross-Origin-Resource-Policy": "same-origin",
}

var contentTypes = map[string]string{
	".html":        "text/html; charset=utf-8",
	".css":         "text/css; charset=utf-8",
	".js":          "text/javascript; charset=utf-8",
	".mjs":         "text/javascript; charset=utf-8",
	".json":        "application/json; charset=utf-8",
	".webmanifest": "application/manifest+json",
	".wasm":        "application/wasm",
	".txt":         "text/plain; charset=utf-8",
	".md":          "text/markdown; charset=utf-8",
	".svg":         "image/svg+xml",
	".png":         "image/png",
	".woff2":       "font/woff2",
}

// Server serves the staged site (staging/: the desktop page, its code, the
// kernel, images and tools). Files answer HTTP Range (images are read on
// demand). Wisp, if set, handles /wisp/.
type Server struct {
	Paths    Paths
	Fallback string       // if set, the kata the page opens when the URL has no ?kata=
	Wisp     http.Handler // the guest network proxy, or nil
}

func (s *Server) resolve(urlPath string) string {
	if strings.ContainsRune(urlPath, 0) {
		return ""
	}
	if strings.HasSuffix(urlPath, "/") {
		urlPath += "index.html"
	}
	return within(s.Paths.Staging, strings.TrimPrefix(urlPath, "/"))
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
	if r.URL.Path == "/"+SiteFile {
		s.site(w, r)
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
	if strings.HasPrefix(r.URL.Path, "/assets/") {
		h.Set("Cache-Control", "public, max-age=31536000, immutable") // content-hashed names
	} else {
		h.Set("Cache-Control", "no-cache")
	}
	h.Set("X-Content-Type-Options", "nosniff")
	// ServeContent answers Range (206, or 416 with bytes */size) and HEAD.
	http.ServeContent(w, r, "", st.ModTime(), f)
}

// site serves dojo.json, with the default kata and the Wisp proxy set for
// this server.
func (s *Server) site(w http.ResponseWriter, r *http.Request) {
	site, err := ReadSite(s.Paths.Staging)
	if err != nil {
		plain(w, r, http.StatusInternalServerError, "run go run ./scripts/stage first: "+err.Error()+"\n")
		return
	}
	if s.Fallback != "" {
		site.Default = s.Fallback
	}
	site.Wisp = ""
	if s.Wisp != nil {
		site.Wisp = "wisp/"
	}
	body, err := site.Marshal()
	if err != nil {
		plain(w, r, http.StatusInternalServerError, err.Error()+"\n")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

// HTTPServer wraps h with timeouts that keep slow or idle clients from
// holding connections forever. There is no read or write timeout: images
// stream for as long as they need, and a read deadline would outlive the
// request on a hijacked WebSocket connection.
func HTTPServer(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    64 << 10,
	}
}

// Start serves s on addr (host:port; port 0 picks one) in the background. It
// returns the base URL, ending in "/", and a function that stops the server.
func (s *Server) Start(addr string) (string, func(), error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", nil, err
	}
	srv := HTTPServer(s)
	go func() { _ = srv.Serve(ln) }()
	return "http://" + ln.Addr().String() + "/", func() { _ = srv.Close() }, nil
}
