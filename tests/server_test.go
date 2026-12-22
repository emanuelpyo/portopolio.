package tests

import (
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deryl/portoku/internal/config"
	"github.com/deryl/portoku/internal/site"
)

func newTestHandler(t *testing.T) *site.Handler {
	t.Helper()
	root, err := filepath.Abs(filepath.Join(".."))
	if err != nil {
		t.Fatal(err)
	}
	tpl, err := site.LoadTemplates(os.DirFS(root), "templates")
	if err != nil {
		t.Fatalf("load templates: %v", err)
	}
	return site.NewHandler(tpl, "Portoku", "development", "http://example.com", log.New(os.Stderr, "", 0))
}

func requestPage(h http.HandlerFunc, method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, target, nil)
	h(rec, req)
	return rec
}

func requireCompleteDocument(t *testing.T, body string) {
	t.Helper()
	for _, marker := range []string{"<!DOCTYPE html>", `<html lang="en"`, "</head>", "<body>", "</body>", "</html>"} {
		if !strings.Contains(body, marker) {
			t.Fatalf("body missing %q", marker)
		}
	}
}

func TestTemplatesLoad(t *testing.T) {
	root, err := filepath.Abs(filepath.Join(".."))
	if err != nil {
		t.Fatal(err)
	}
	tpl, err := site.LoadTemplates(os.DirFS(root), "templates")
	if err != nil {
		t.Fatalf("load templates: %v", err)
	}
	if tpl == nil {
		t.Fatal("nil templates")
	}
}

func TestHomeRenders(t *testing.T) {
	h := newTestHandler(t)
	rec := requestPage(h.Home, http.MethodGet, "/")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	requireCompleteDocument(t, body)
	for _, marker := range []string{
		"<title>Deryl Pyo — Web Developer &amp; IT Infrastructure</title>",
		`<meta name="description" content="Portfolio of Deryl Pyo`,
		`<link rel="canonical" href="http://example.com/">`,
		`<meta property="og:image" content="http://example.com/public/images/profile/About2.jpg">`,
		`<meta name="twitter:card" content="summary_large_image">`,
		`<link rel="icon" href="/public/images/icons/favicon.ico" sizes="any">`,
		"/public/css/main.css",
		`class="site-footer"`,
	} {
		if !strings.Contains(body, marker) {
			t.Fatalf("body missing %q", marker)
		}
	}
}

func TestProjectsRendersCompleteDocument(t *testing.T) {
	h := newTestHandler(t)
	rec := requestPage(h.Projects, http.MethodGet, "/projects")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	requireCompleteDocument(t, body)
	for _, marker := range []string{
		"<title>Deryl Pyo</title>",
		`<link rel="canonical" href="http://example.com/projects">`,
		`class="projects-page"`,
		"/public/css/main.css",
	} {
		if !strings.Contains(body, marker) {
			t.Fatalf("body missing %q", marker)
		}
	}
	if strings.Contains(body, `class="hero__stage"`) {
		t.Fatal("projects page should not render homepage hero")
	}
}

func TestJourneyRendersCompleteDocument(t *testing.T) {
	h := newTestHandler(t)
	rec := requestPage(h.Journey, http.MethodGet, "/journey")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	requireCompleteDocument(t, body)
	for _, marker := range []string{
		"<title>Journey — Deryl Pyo</title>",
		`<link rel="canonical" href="http://example.com/journey">`,
		`class="journey-page"`,
		"/public/css/main.css",
	} {
		if !strings.Contains(body, marker) {
			t.Fatalf("body missing %q", marker)
		}
	}
}

func TestHomeNotFound(t *testing.T) {
	h := newTestHandler(t)
	rec := requestPage(h.Home, http.MethodGet, "/nope")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	body := rec.Body.String()
	requireCompleteDocument(t, body)
	for _, marker := range []string{
		"<title>Page not found — Deryl Pyo</title>",
		`class="error-page"`,
		`href="/">`,
	} {
		if !strings.Contains(body, marker) {
			t.Fatalf("body missing %q", marker)
		}
	}
	if strings.Contains(body, `rel="canonical"`) {
		t.Fatal("404 page should not emit a canonical URL")
	}
}

func TestMetadataAssetsExist(t *testing.T) {
	root, err := filepath.Abs(filepath.Join(".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, asset := range []string{
		"public/images/icons/favicon.ico",
		"public/images/icons/favicon-32x32.png",
		"public/images/icons/apple-touch-icon.png",
		"public/images/icons/favicon.svg",
		"public/images/profile/About.webp",
		"public/images/profile/About2.jpg",
		"public/images/profile/Lanyard_depan.webp",
		"public/images/profile/Lanyard_belakang.webp",
		"public/js/main.js",
		"public/css/main.css",
	} {
		if _, err := os.Stat(filepath.Join(root, asset)); err != nil {
			t.Fatalf("metadata asset %s: %v", asset, err)
		}
	}
}

func TestConfigDefaults(t *testing.T) {
	for _, k := range []string{"APP_ENV", "APP_NAME", "SERVER_HOST", "SERVER_PORT", "SITE_BASE_URL"} {
		t.Setenv(k, "")
	}
	cfg := config.Load()
	if cfg.Port != "3000" {
		t.Fatalf("port = %q, want 3000", cfg.Port)
	}
	if cfg.Addr() != "127.0.0.1:3000" {
		t.Fatalf("addr = %q", cfg.Addr())
	}
	if cfg.BaseURL != "" {
		t.Fatalf("base URL = %q, want empty", cfg.BaseURL)
	}
	if !cfg.IsDevelopment() {
		t.Fatalf("env should default to development")
	}
}
