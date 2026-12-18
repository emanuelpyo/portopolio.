# Portoku

Personal portfolio website built with Go and native web technologies.

The project is developed incrementally. The current state includes the hero, Lanyard badge, scroll-driven panels, footer, About drawer, Projects and Journey pages, and a custom 404 page.

## Technology stack

- Go (standard library `net/http`, `html/template`)
- HTML5, CSS3, vanilla JavaScript (ES modules)
- No CSS framework, no frontend framework, no database
- Optional dev-only build: React + Three.js lanyard source in `src/lanyard/` bundled by esbuild to `public/js/vendor/lanyard.js`

## Prerequisites

- Go 1.27.3 or newer (matches `go.mod`)
- Node.js only when rebuilding the lanyard bundle or checking the CSS bundle

## Installation

```bash
cd /Applications/XAMPP/xamppfiles/htdocs/portoku
go mod tidy
```

## Run the application

```bash
go run ./cmd/server
```

Open http://127.0.0.1:3000

The server serves the homepage at `/`, `/projects`, `/journey`, `/public/` static assets, and a custom 404 page for unknown routes.

## Environment configuration

Configuration is read from environment variables. Copy `.env.example` to `.env` for reference; the application does not load `.env` itself, so export the variables in your shell or rely on the defaults.

| Variable | Default | Purpose |
|---|---|---|
| `APP_ENV` | `development` | environment name |
| `APP_NAME` | `Portoku` | site name |
| `SERVER_HOST` | `127.0.0.1` | bind address |
| `SERVER_PORT` | `3000` | bind port |
| `PROJECT_ROOT` | auto-detected repo root | project root used to locate `templates/` and `public/` |
| `SITE_BASE_URL` | empty | canonical origin (for example `https://example.com`); canonical/OG URLs are omitted when empty |

`PROJECT_ROOT` defaults to the binary's source-relative repository root or the current working directory, so `go run ./cmd/server` works from the project root. When running a built binary from another directory, set `PROJECT_ROOT` to the project directory.

`SITE_BASE_URL` must be an absolute `http` or `https` URL with a host and no query, fragment, or user info. Invalid values fail startup.

## Security and static serving

- Static files under `public/` are served only for existing regular files. Directory listing is disabled.
- Dotfiles (any path segment starting with `.`) and `public/reference/` are blocked with 404.
- Responses include CSP, `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, and `Permissions-Policy` headers.
- Canonical and Open Graph URLs are derived only from `SITE_BASE_URL`, never from the request `Host` header.
- Only `GET` and `HEAD` are allowed; other methods return 405.

## Directory overview

```text
cmd/server/      application entry point
internal/        config, server, and site packages
templates/       Go templates
public/          css, js, images, fonts, documents
src/lanyard/     lanyard source bundled to public/js/vendor/lanyard.js
docs/            architecture, development, design, and asset docs
tests/           Go tests
```

## Build and validation

```bash
gofmt -w cmd internal tests
go test ./...
go vet ./...
go build ./...
```

Optional frontend checks:

```bash
node --check public/js/main.js
node -e "const esbuild=require('esbuild'); esbuild.buildSync({entryPoints:['public/css/main.css'],bundle:true,write:false,loader:{'.css':'css'}})"
npm run build:lanyard
```

Build the binary explicitly with:

```bash
go build -o bin/portoku ./cmd/server
```
