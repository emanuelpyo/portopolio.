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
	"github.com/deryl/portoku/internal/server"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join(".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func newTestServer(t *testing.T, baseURL string) *server.Server {
	t.Helper()
	cfg := config.Config{
		Env:     "test",
		Name:    "Portoku",
		Host:    "127.0.0.1",
		Port:    "3000",
		BaseURL: baseURL,
	}
	srv, err := server.New(cfg, repoRoot(t), log.New(os.Stderr, "", 0))
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	return srv
}

func serve(srv *server.Server, method, target, host string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	if host != "" {
		req.Host = host
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func TestServerRouting(t *testing.T) {
	srv := newTestServer(t, "https://example.com")

	for _, target := range []string{"/", "/projects", "/journey"} {
		rec := serve(srv, http.MethodGet, target, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", target, rec.Code)
		}
		requireCompleteDocument(t, rec.Body.String())
	}

	rec := serve(srv, http.MethodGet, "/nope", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /nope status = %d, want 404", rec.Code)
	}
	body := rec.Body.String()
	requireCompleteDocument(t, body)
	if !strings.Contains(body, `class="error-page"`) {
		t.Fatal("custom 404 page not rendered")
	}
	if strings.Contains(body, `rel="canonical"`) {
		t.Fatal("404 page should not emit canonical URL")
	}
}

func TestStaticFileServing(t *testing.T) {
	srv := newTestServer(t, "https://example.com")

	for _, asset := range []string{
		"/public/css/main.css",
		"/public/css/base/variables.css",
		"/public/js/main.js",
		"/public/js/vendor/lanyard.js",
		"/public/images/icons/favicon.ico",
		"/public/images/icons/favicon-32x32.png",
		"/public/images/icons/favicon.svg",
		"/public/images/profile/About.webp",
		"/public/images/profile/About2.jpg",
		"/public/images/profile/Lanyard_depan.webp",
		"/public/images/background/card2.png",
	} {
		rec := serve(srv, http.MethodGet, asset, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", asset, rec.Code)
		}
		if rec.Body.Len() == 0 {
			t.Fatalf("GET %s returned empty body", asset)
		}
	}
}

func TestStaticFileHardening(t *testing.T) {
	srv := newTestServer(t, "https://example.com")

	for _, target := range []string{
		"/public/",
		"/public/css/",
		"/public/images/",
		"/public/reference/",
		"/public/reference/lanyard/lanyard.js",
		"/public/.DS_Store",
		"/public/css/.hidden",
		"/public/images/.DS_Store",
	} {
		rec := serve(srv, http.MethodGet, target, "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s status = %d, want 404", target, rec.Code)
		}
	}
}

func TestHTTPMethods(t *testing.T) {
	srv := newTestServer(t, "https://example.com")

	for _, test := range []struct {
		method string
		target string
		want   int
	}{
		{http.MethodPost, "/", http.StatusMethodNotAllowed},
		{http.MethodPut, "/projects", http.StatusMethodNotAllowed},
		{http.MethodPost, "/public/css/main.css", http.StatusMethodNotAllowed},
		{http.MethodHead, "/", http.StatusOK},
		{http.MethodHead, "/public/css/main.css", http.StatusOK},
	} {
		rec := serve(srv, test.method, test.target, "")
		if rec.Code != test.want {
			t.Fatalf("%s %s status = %d, want %d", test.method, test.target, rec.Code, test.want)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	srv := newTestServer(t, "https://example.com")

	for _, target := range []string{"/", "/public/css/main.css", "/nope"} {
		rec := serve(srv, http.MethodGet, target, "")
		header := rec.Header()
		checks := map[string]string{
			"X-Content-Type-Options": "nosniff",
			"Referrer-Policy":        "strict-origin-when-cross-origin",
			"X-Frame-Options":        "DENY",
		}
		for key, want := range checks {
			if got := header.Get(key); got != want {
				t.Fatalf("GET %s %s = %q, want %q", target, key, got, want)
			}
		}
		if csp := header.Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'self'") {
			t.Fatalf("GET %s CSP = %q", target, csp)
		}
	}
}

func TestCanonicalURLUsesConfiguredBase(t *testing.T) {
	srv := newTestServer(t, "https://portfolio.example/")

	rec := serve(srv, http.MethodGet, "/projects", "evil.example")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, marker := range []string{
		`<link rel="canonical" href="https://portfolio.example/projects">`,
		`<meta property="og:url" content="https://portfolio.example/projects">`,
		`<meta property="og:image" content="https://portfolio.example/public/images/profile/About2.jpg">`,
		`<meta name="twitter:image" content="https://portfolio.example/public/images/profile/About2.jpg">`,
	} {
		if !strings.Contains(body, marker) {
			t.Fatalf("body missing %q", marker)
		}
	}
	if strings.Contains(body, "evil.example") {
		t.Fatal("untrusted Host leaked into rendered metadata")
	}
}

func TestCanonicalURLOmittedWithoutBaseURL(t *testing.T) {
	srv := newTestServer(t, "")

	rec := serve(srv, http.MethodGet, "/", "evil.example")
	body := rec.Body.String()
	if strings.Contains(body, `rel="canonical"`) {
		t.Fatal("canonical URL should be omitted without SITE_BASE_URL")
	}
	if strings.Contains(body, `property="og:url"`) {
		t.Fatal("og:url should be omitted without SITE_BASE_URL")
	}
	if strings.Contains(body, `property="og:image"`) {
		t.Fatal("og:image should be omitted without SITE_BASE_URL")
	}
	if strings.Contains(body, "evil.example") {
		t.Fatal("untrusted Host leaked into rendered metadata")
	}
}

func TestInvalidBaseURLRejected(t *testing.T) {
	for _, raw := range []string{
		"example.com",
		"ftp://example.com",
		"https://user:pass@example.com",
		"https://example.com/?q=1",
		"https://example.com/#fragment",
	} {
		cfg := config.Config{Env: "test", Name: "Portoku", Host: "127.0.0.1", Port: "3000", BaseURL: raw}
		if _, err := server.New(cfg, repoRoot(t), log.New(os.Stderr, "", 0)); err == nil {
			t.Fatalf("server.New accepted invalid base URL %q", raw)
		}
	}
}

func TestProjectRootResolution(t *testing.T) {
	root := repoRoot(t)

	t.Setenv("PROJECT_ROOT", root)
	if got := server.ProjectRoot(); got != root {
		t.Fatalf("ProjectRoot with env = %q, want %q", got, root)
	}

	t.Setenv("PROJECT_ROOT", "")
	if got := server.ProjectRoot(); got != root {
		t.Fatalf("default ProjectRoot = %q, want %q", got, root)
	}
}

func TestPrimaryImageAssetsOptimized(t *testing.T) {
	for _, asset := range []string{
		"public/images/profile/Lanyard_depan.webp",
		"public/images/profile/Lanyard_belakang.webp",
		"public/images/profile/About.webp",
		"public/images/profile/About2.jpg",
	} {
		info, err := os.Stat(filepath.Join(repoRoot(t), asset))
		if err != nil {
			t.Fatalf("stat %s: %v", asset, err)
		}
		if info.Size() > 300*1024 {
			t.Fatalf("%s size = %d bytes, want <= 307200", asset, info.Size())
		}
	}
}

func TestLanyardBundleLoadedOnlyWhenNeeded(t *testing.T) {
	root := repoRoot(t)
	mainJS, err := os.ReadFile(filepath.Join(root, "public/js/main.js"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(mainJS), "vendor/lanyard.js") {
		t.Fatal("main.js must not import the lanyard bundle globally")
	}

	heroJS, err := os.ReadFile(filepath.Join(root, "public/js/sections/hero.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(heroJS), `import("/public/js/vendor/lanyard.js")`) {
		t.Fatal("hero.js should dynamically import the lanyard bundle")
	}
}
