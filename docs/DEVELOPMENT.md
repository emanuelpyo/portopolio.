# Development

## Start the server

```bash
go run ./cmd/server
```

Templates are parsed once at startup, not reloaded per request. Restart the server after changing Go code or templates. Static files under `public/` are read from disk per request, so browser edits appear on refresh.

## Stop the server

Press `Ctrl+C`. The process shuts down gracefully.

## Format

```bash
gofmt -w cmd internal tests
```

## Test

```bash
go test ./...
```

The test suite covers template rendering, SEO metadata, routing, custom 404, static file serving and hardening (directory listing, dotfiles, `public/reference/`), HTTP methods, security headers, base URL validation, `PROJECT_ROOT` resolution, optimized image assets, and conditional lanyard loading.

## Vet and build

```bash
go vet ./...
go build ./...
```

## Build a binary

```bash
go build -o bin/portoku ./cmd/server
./bin/portoku
```

`PROJECT_ROOT` is auto-detected from the repository root or current working directory. Set `PROJECT_ROOT=/path/to/portoku` if the binary runs outside the repository.

## Add a template page

1. Create `templates/pages/<name>.html` with `{{define "<name>.html"}}...{{end}}`.
2. Register the file in `pageFiles` in `internal/site/templates.go`.
3. Add a handler in `internal/site/handler.go` and a route in `internal/server/server.go`.

## Add a CSS module

Create the file under the matching subfolder of `public/css/` and import it from `public/css/main.css` with `@import url("...");`.

- `base/` for reset, variables, typography, accessibility helpers
- `components/` for reusable UI parts
- `sections/` for page sections
- `pages/` for shared static page styles (`static-pages.css`)

Validate the CSS bundle without writing an output file:

```bash
node -e "const esbuild=require('esbuild'); const r=esbuild.buildSync({entryPoints:['public/css/main.css'],bundle:true,write:false,loader:{'.css':'css'},logLevel:'warning'}); console.log(r.warnings.length)"
```

## Add a JavaScript module

Create the file under `public/js/components/` or `public/js/sections/` and import it from `public/js/main.js` using a relative ES module path. Keep heavy optional bundles out of the global entry; `public/js/sections/hero.js` dynamically imports `public/js/vendor/lanyard.js` only when `[data-lanyard-root]` exists.

## Rebuild lanyard bundle

`src/lanyard/entry.jsx` is the React + Three.js source for the lanyard badge. Rebuild only when changing that source:

```bash
npm run build:lanyard
```

Output overwrites `public/js/vendor/lanyard.js` and `public/js/vendor/lanyard.css`.
