package httpapp

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/jrswab/go-htmx-forge/config"
	"github.com/jrswab/go-htmx-forge/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// @anchor:httpapp:composition request-serving router, middleware policy, routes
// New builds the fully composed application handler.
// staticFS and mediaFS must already be rooted by the caller.
// corsOrigins are exact allowed origins for app routes only; empty disables CORS.
// Invalid or wildcard origins panic (fail closed; same class as config startup reject).
func New(staticFS fs.FS, mediaFS fs.FS, corsOrigins []string) http.Handler {
	return newApp(staticFS, mediaFS, corsOrigins)
}

// newApp is the package-local constructor so tests can register probe routes
// without asserting that the public seam is a *chi.Mux.
func newApp(staticFS fs.FS, mediaFS fs.FS, corsOrigins []string) *chi.Mux {
	if err := config.ValidateCORSOrigins(corsOrigins); err != nil {
		// deliberate: constructor invariant; panic matches config hard-fail at startup
		panic("httpapp.New: " + err.Error())
	}

	r := chi.NewRouter()

	// Global middleware (order owned here). Security headers are outermost so
	// every response, including recovered panics and 404s, carries them.
	r.Use(securityHeaders)
	r.Use(middleware.Compress(5, "text/html", "text/css", "application/javascript", "application/json", "text/javascript"))
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// CORS on app routes only. Applied at mux level with path exclusion so
	// OPTIONS preflight is handled (group-scoped CORS misses method-not-allowed).
	// Never pass origins to chi with '*' — chi would treat that as allow-all.
	if len(corsOrigins) > 0 {
		// Copy so callers cannot mutate policy after construction.
		allowed := append([]string(nil), corsOrigins...)
		appCORS := cors.Handler(cors.Options{
			AllowedOrigins: allowed,
			AllowedMethods: []string{"GET", "OPTIONS"},
			AllowedHeaders: []string{
				"Accept",
				"Content-Type",
				"Origin",
				"hx-request",
			},
			// Exact list only; do not fall back to chi's default ["*"].
			AllowOriginFunc: nil,
		})
		r.Use(func(next http.Handler) http.Handler {
			withCORS := appCORS(next)
			return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if isFileRoute(req.URL.Path) {
					next.ServeHTTP(w, req)
					return
				}
				withCORS.ServeHTTP(w, req)
			})
		})
	}

	r.Get("/", handlers.Home)

	// Static / media: FileServer semantics, but directories never produce a
	// filename listing; only index.html content or 404. No CORS policy.
	staticHandler := noDirListing(staticFS, "/static")
	r.Handle("/static/*", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		extendFileWriteDeadline(w)
		if strings.HasSuffix(req.URL.Path, ".js") {
			w.Header().Set("Content-Type", "application/javascript")
		}
		staticHandler.ServeHTTP(w, req)
	}))
	mediaHandler := noDirListing(mediaFS, "/media")
	r.Handle("/media/*", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		extendFileWriteDeadline(w)
		mediaHandler.ServeHTTP(w, req)
	}))

	return r
}

// fileWriteTimeout is the per-request write bound for file downloads, longer
// than the server-wide 15s WriteTimeout so large files are not cut off.
const fileWriteTimeout = 5 * time.Minute

// extendFileWriteDeadline raises the response write deadline for file routes.
// It is best-effort: writers without deadline support (httptest, custom
// wrappers) return http.ErrNotSupported, which is ignored.
func extendFileWriteDeadline(w http.ResponseWriter) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(fileWriteTimeout))
}

// contentSecurityPolicy allows only self-hosted scripts and styles. Datastar
// evaluates data-* expressions with Function(), so 'unsafe-eval' is required
// for Datastar compatibility; see .mem/frontend/csp.md.
const contentSecurityPolicy = "default-src 'self'; script-src 'self' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'"

// securityHeaders sets the app-wide browser security policy on every response.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, req)
	})
}

// noDirListing serves a rooted fsys mounted at mount with normal FileServer
// semantics (files, index.html in directories, range requests, Content-Type
// detection) but never a filename listing: a directory without index.html
// returns 404, with or without a trailing slash. The name is cleaned against
// the root so traversal never escapes the fsys.
func noDirListing(fsys fs.FS, mount string) http.Handler {
	fileServer := http.StripPrefix(mount, http.FileServer(http.FS(fsys)))
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		name := strings.TrimPrefix(req.URL.Path, mount)
		name = strings.TrimPrefix(name, "/")
		// Clean against "/" clamps any traversal to the fsys root.
		name = path.Clean("/" + name)
		name = strings.TrimPrefix(name, "/")
		if name == "" {
			name = "."
		}

		info, err := fs.Stat(fsys, name)
		if err != nil {
			http.NotFound(w, req)
			return
		}
		if info.IsDir() {
			// Require a non-directory index.html; a directory named
			// index.html would otherwise let FileServer emit a listing.
			indexInfo, err := fs.Stat(fsys, path.Join(name, "index.html"))
			if err != nil || indexInfo.IsDir() {
				http.NotFound(w, req)
				return
			}
		}

		// Directories without a trailing slash get a canonical redirect that
		// keeps the mount prefix in Location.
		if info.IsDir() && !strings.HasSuffix(req.URL.Path, "/") {
			target := mount + "/"
			if name != "." {
				target = mount + "/" + name + "/"
			}
			if req.URL.RawQuery != "" {
				target += "?" + req.URL.RawQuery
			}
			http.Redirect(w, req, target, http.StatusMovedPermanently)
			return
		}

		// Serve through the plain FileServer against the prefixed URL path so
		// index serving and range requests keep standard behavior.
		rooted := req.Clone(req.Context())
		u := *req.URL
		switch {
		case name == ".":
			u.Path = mount + "/"
		case info.IsDir():
			u.Path = mount + "/" + name + "/"
		default:
			u.Path = mount + "/" + name
		}
		rooted.URL = &u
		fileServer.ServeHTTP(w, rooted)
	})
}

func isFileRoute(path string) bool {
	return strings.HasPrefix(path, "/static/") || strings.HasPrefix(path, "/media/") ||
		path == "/static" || path == "/media"
}
