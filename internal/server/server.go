package server

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/deryl/portoku/internal/config"
	"github.com/deryl/portoku/internal/site"
)

const (
	publicPrefix = "/public/"
	cspPolicy    = "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"
)

type Server struct {
	http   *http.Server
	logger *log.Logger
	cfg    config.Config
}

func New(cfg config.Config, root string, logger *log.Logger) (*Server, error) {
	baseURL, err := config.NormalizeBaseURL(cfg.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}

	templates, err := site.LoadTemplates(os.DirFS(root), "templates")
	if err != nil {
		return nil, fmt.Errorf("load templates: %w", err)
	}

	assets, err := fs.Sub(os.DirFS(root), "public")
	if err != nil {
		return nil, fmt.Errorf("static assets: %w", err)
	}

	handler := site.NewHandler(templates, cfg.Name, cfg.Env, baseURL, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", handler.Home)
	mux.HandleFunc("GET /projects", handler.Projects)
	mux.HandleFunc("GET /journey", handler.Journey)
	mux.Handle("GET /public/", staticHandler(assets))

	return &Server{
		cfg:    cfg,
		logger: logger,
		http: &http.Server{
			Addr:              cfg.Addr(),
			Handler:           securityHeaders(mux),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
	}, nil
}

func ProjectRoot() string {
	if v := os.Getenv("PROJECT_ROOT"); v != "" {
		return v
	}

	candidates := make([]string, 0, 4)
	if _, file, _, ok := runtime.Caller(0); ok {
		candidates = append(candidates, filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..")))
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, wd, filepath.Clean(filepath.Join(wd, "..", "..")))
	}
	for _, dir := range candidates {
		if info, err := os.Stat(filepath.Join(dir, "templates", "layouts")); err == nil && info.IsDir() {
			return dir
		}
	}
	return "."
}

func (s *Server) ListenAndServe() error {
	s.logger.Printf("starting %s", s.cfg)
	if err := s.http.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Printf("shutting down")
	return s.http.Shutdown(ctx)
}

func (s *Server) Handler() http.Handler {
	return s.http.Handler
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Content-Security-Policy", cspPolicy)
		next.ServeHTTP(w, r)
	})
}

func staticHandler(assets fs.FS) http.Handler {
	files := http.FileServerFS(assets)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, publicPrefix)
		if name == r.URL.Path || name == "" {
			http.NotFound(w, r)
			return
		}

		clean := path.Clean("/" + name)[1:]
		if clean != name || isBlockedAsset(clean) {
			http.NotFound(w, r)
			return
		}

		info, err := fs.Stat(assets, clean)
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}

		cloned := r.Clone(r.Context())
		cloned.URL.Path = "/" + clean
		files.ServeHTTP(w, cloned)
	})
}

func isBlockedAsset(name string) bool {
	for _, segment := range strings.Split(name, "/") {
		if strings.HasPrefix(segment, ".") || strings.EqualFold(segment, "reference") {
			return true
		}
	}
	return false
}
