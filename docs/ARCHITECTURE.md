# Architecture

## Entry point

`cmd/server/main.go` loads configuration, constructs the server, runs it in a goroutine, and waits for either a startup error or an OS interrupt (`SIGINT`/`SIGTERM`). On interrupt it performs a graceful shutdown with a 10 second timeout.

## Configuration flow

`internal/config/config.go` reads environment variables with sensible defaults and exposes `Config`. `Config.Addr()` joins host and port. `Config.String()` gives a readable startup log line. `NormalizeBaseURL` validates and normalizes `SITE_BASE_URL`; invalid values fail startup. No `.env` file is parsed; defaults keep the app runnable with no configuration.

## HTTP server

`internal/server/server.go` builds an `http.Server` with explicit timeouts:

- `ReadHeaderTimeout` 5s
- `ReadTimeout` 15s
- `WriteTimeout` 30s
- `IdleTimeout` 60s

Routes are registered on a `http.ServeMux`:

| Pattern | Handler |
|---|---|
| `GET /` | homepage, or custom 404 for unknown paths |
| `GET /projects` | Projects page |
| `GET /journey` | Journey page |
| `GET /public/` | hardened static file server for `public/` |

`PROJECT_ROOT` resolution checks the environment variable, then the repository root relative to the server package, then the current working directory. Templates are loaded from `<root>/templates`, static assets from `<root>/public`.

Security middleware adds `Content-Security-Policy`, `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, and `Permissions-Policy` to every response. Static serving rejects directory requests, directory listings, dotfile segments, and `public/reference/`.

## Templates

`internal/site/templates.go` parses all files in `templates/layouts/` and `templates/partials/`, then parses each page in `templates/pages/` into the same template set. Rendering executes a named template (for the homepage, `base.html`) into a buffer before writing, so a render error does not emit a half-written page.

Templates are loaded once at startup. A template error fails startup explicitly instead of appearing at request time.

## Handlers

`internal/site/handler.go` owns the `Handler` type and receives its dependencies (`Templates`, app name, environment, baseURL, logger) through `NewHandler`. Handlers never touch globals. Canonical, Open Graph, and Twitter image URLs are built from the configured `SITE_BASE_URL` only, never from request `Host` or `X-Forwarded-Proto`; when `SITE_BASE_URL` is empty those URLs are omitted.

## Static assets

`public/` is served through `http.FileServerFS` under `/public/` behind a handler that validates the asset path and rejects non-files. CSS and JS entry points are referenced as `/public/css/main.css` and `/public/js/main.js`.

`public/js/main.js` imports only lightweight section modules. The lanyard bundle at `public/js/vendor/lanyard.js` is dynamically imported by `public/js/sections/hero.js` only when `[data-lanyard-root]` exists.

## Directory responsibilities

| Directory | Responsibility |
|---|---|
| `cmd/server` | process startup only |
| `internal/config` | environment parsing and base URL validation |
| `internal/server` | transport, routing, static hardening, security headers, lifecycle |
| `internal/site` | page logic and template rendering |
| `templates` | server-rendered markup |
| `public` | browser assets |
| `src/lanyard` | React + Three.js lanyard source bundled to `public/js/vendor/lanyard.js` |
| `docs` | documentation |
| `tests` | automated tests |

## Design decisions

- Templates and public assets are read from disk rather than embedded, so development edits appear without a rebuild. Embedding can replace this later if a single-binary deployment is needed.
- No router library: `net/http` pattern matching is enough for this scope.
- No global state: dependencies are passed explicitly.
- The lanyard bundle is the only frontend dependency built with React + Three.js + esbuild; existing source was kept and vendored output is used by the native page.
