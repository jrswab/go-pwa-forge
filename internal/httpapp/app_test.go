package httpapp

import (
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func testFS() (staticFS, mediaFS fs.FS) {
	staticFS = fstest.MapFS{
		"hello.txt": &fstest.MapFile{Data: []byte("static-hello")},
		"app.js":    &fstest.MapFile{Data: []byte("console.log(1)")},
	}
	mediaFS = fstest.MapFS{
		"pic.txt": &fstest.MapFile{Data: []byte("media-pic")},
	}
	return staticFS, mediaFS
}

func newTestHandler(origins ...string) http.Handler {
	s, m := testFS()
	var o []string
	if len(origins) > 0 {
		o = origins
	}
	return New(s, m, o)
}

func TestSeamCallable(t *testing.T) {
	h := newTestHandler()
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/nope", nil))
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status %d", rr.Code)
	}
}

func TestNew_RejectsWildcardOrigins(t *testing.T) {
	s, m := testFS()
	for _, origins := range [][]string{
		{"*"},
		{"https://app.example.com", "*"},
		{"https://*.example.com"},
		{""},
		{"not-a-url"},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("New(%v): want panic", origins)
				}
			}()
			_ = New(s, m, origins)
		}()
	}
}

func TestHomeOK(t *testing.T) {
	h := newTestHandler()
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d body %q", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if !strings.Contains(body, "progressive web app") {
		t.Fatalf("home body missing marker: %q", body)
	}
	if !strings.Contains(body, "Welcome to the Site") {
		t.Fatalf("home body missing title: %q", body)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("Content-Type %q", ct)
	}
}

func TestStaticAndMedia(t *testing.T) {
	h := newTestHandler()

	t.Run("static hit", func(t *testing.T) {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/static/hello.txt", nil))
		if rr.Code != http.StatusOK || rr.Body.String() != "static-hello" {
			t.Fatalf("status %d body %q", rr.Code, rr.Body.String())
		}
	})

	t.Run("static js content-type", func(t *testing.T) {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/static/app.js", nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("status %d", rr.Code)
		}
		ct := rr.Header().Get("Content-Type")
		if ct != "application/javascript" {
			t.Fatalf("Content-Type %q", ct)
		}
	})

	t.Run("static miss", func(t *testing.T) {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/static/missing.txt", nil))
		if rr.Code != http.StatusNotFound {
			t.Fatalf("status %d", rr.Code)
		}
	})

	t.Run("media hit", func(t *testing.T) {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/media/pic.txt", nil))
		if rr.Code != http.StatusOK || rr.Body.String() != "media-pic" {
			t.Fatalf("status %d body %q", rr.Code, rr.Body.String())
		}
	})

	t.Run("media miss", func(t *testing.T) {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/media/nope.txt", nil))
		if rr.Code != http.StatusNotFound {
			t.Fatalf("status %d", rr.Code)
		}
	})

	t.Run("prefix isolation", func(t *testing.T) {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/static/pic.txt", nil))
		if rr.Code != http.StatusNotFound {
			t.Fatalf("static must not serve media file, status %d", rr.Code)
		}
		rr = httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/media/hello.txt", nil))
		if rr.Code != http.StatusNotFound {
			t.Fatalf("media must not serve static file, status %d", rr.Code)
		}
	})

	t.Run("empty media MapFS miss", func(t *testing.T) {
		s, _ := testFS()
		h := New(s, fstest.MapFS{}, nil)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/media/any.txt", nil))
		if rr.Code != http.StatusNotFound {
			t.Fatalf("status %d", rr.Code)
		}
	})

	t.Run("empty host media dir miss", func(t *testing.T) {
		s, _ := testFS()
		dir := t.TempDir()
		h := New(s, os.DirFS(dir), nil)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/media/missing.bin", nil))
		if rr.Code != http.StatusNotFound {
			t.Fatalf("status %d", rr.Code)
		}
	})

	t.Run("missing media root path miss", func(t *testing.T) {
		s, _ := testFS()
		// DirFS of a path that does not exist: Open fails → FileServer 404 class.
		missing := filepath.Join(t.TempDir(), "no-such-media-root")
		h := New(s, os.DirFS(missing), nil)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/media/x.txt", nil))
		if rr.Code != http.StatusNotFound {
			t.Fatalf("status %d", rr.Code)
		}
	})
}

func TestDirectoryListingDisabled(t *testing.T) {
	staticFS := fstest.MapFS{
		"hello.txt":            &fstest.MapFile{Data: []byte("static-hello")},
		"sub/child-static.txt": &fstest.MapFile{Data: []byte("nested-static")},
		"withindex/index.html": &fstest.MapFile{Data: []byte("static-index-page")},
		"withindex/other.txt":  &fstest.MapFile{Data: []byte("other-static")},
	}
	mediaFS := fstest.MapFS{
		"pic.txt":                 &fstest.MapFile{Data: []byte("media-pic")},
		"sub/child-media.txt":     &fstest.MapFile{Data: []byte("nested-media")},
		"withindex/index.html":    &fstest.MapFile{Data: []byte("media-index-page")},
		"bad/index.html/leak.txt": &fstest.MapFile{Data: []byte("leaked")},
	}
	h := New(staticFS, mediaFS, nil)

	for _, tc := range []struct {
		path      string
		forbidden string
	}{
		{"/static/", "hello.txt"},
		{"/media/", "pic.txt"},
		{"/static", "hello.txt"},
		{"/media", "pic.txt"},
		{"/static/sub/", "child-static.txt"},
		{"/media/sub/", "child-media.txt"},
		{"/static/sub", "child-static.txt"},
		{"/media/sub", "child-media.txt"},
		{"/media/bad/", "leak.txt"},
		{"/media/bad", "leak.txt"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			rr := httptest.NewRecorder()
			h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rr.Code != http.StatusNotFound {
				t.Fatalf("status %d, want 404 (body %q)", rr.Code, rr.Body.String())
			}
			body := rr.Body.String()
			if strings.Contains(body, tc.forbidden) || strings.Contains(body, "Index of") {
				t.Fatalf("directory listing leaked: %q", body)
			}
		})
	}

	for _, tc := range []struct {
		path      string
		want      string
		forbidden string
	}{
		{"/static/withindex/", "static-index-page", "other.txt"},
		{"/media/withindex/", "media-index-page", ""},
	} {
		t.Run("index "+tc.path, func(t *testing.T) {
			rr := httptest.NewRecorder()
			h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rr.Code != http.StatusOK {
				t.Fatalf("status %d body %q", rr.Code, rr.Body.String())
			}
			body := rr.Body.String()
			if !strings.Contains(body, tc.want) {
				t.Fatalf("index body missing %q: %q", tc.want, body)
			}
			if tc.forbidden != "" && strings.Contains(body, tc.forbidden) {
				t.Fatalf("directory listing leaked: %q", body)
			}
		})
	}

	for _, tc := range []struct {
		path     string
		location string
	}{
		{"/static/withindex", "/static/withindex/"},
		{"/media/withindex", "/media/withindex/"},
		{"/static/withindex?x=1", "/static/withindex/?x=1"},
	} {
		t.Run("index redirect "+tc.path, func(t *testing.T) {
			rr := httptest.NewRecorder()
			h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rr.Code != http.StatusMovedPermanently {
				t.Fatalf("status %d, want 301 (body %q)", rr.Code, rr.Body.String())
			}
			if loc := rr.Header().Get("Location"); loc != tc.location {
				t.Fatalf("Location %q, want %q", loc, tc.location)
			}
		})
	}

	t.Run("media traversal cannot escape to static", func(t *testing.T) {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/media/../static/hello.txt", nil))
		if rr.Code != http.StatusNotFound {
			t.Fatalf("status %d, want 404 (body %q)", rr.Code, rr.Body.String())
		}
		if strings.Contains(rr.Body.String(), "static-hello") {
			t.Fatalf("traversal escaped media root: %q", rr.Body.String())
		}
	})

	t.Run("media double slash canonicalizes", func(t *testing.T) {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/media//pic.txt", nil))
		if rr.Code != http.StatusOK || rr.Body.String() != "media-pic" {
			t.Fatalf("status %d body %q", rr.Code, rr.Body.String())
		}
	})
}

type writeDeadlineRecorder struct {
	*httptest.ResponseRecorder
	deadlines []time.Time
}

func (w *writeDeadlineRecorder) SetWriteDeadline(t time.Time) error {
	w.deadlines = append(w.deadlines, t)
	return nil
}

func TestFileRoutesExtendWriteDeadline(t *testing.T) {
	const fileTimeout = 5 * time.Minute
	h := newTestHandler()

	assertDeadline := func(t *testing.T, deadlines []time.Time, before, after time.Time) {
		t.Helper()
		if len(deadlines) != 1 {
			t.Fatalf("SetWriteDeadline called %d times, want 1", len(deadlines))
		}
		if deadlines[0].Before(before) || deadlines[0].After(after) {
			t.Fatalf("deadline %v not in [%v, %v]", deadlines[0], before, after)
		}
	}

	for _, tc := range []struct {
		path string
		body string
	}{
		{"/static/hello.txt", "static-hello"},
		{"/media/pic.txt", "media-pic"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			before := time.Now()
			w := &writeDeadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
			h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			after := time.Now()
			if w.Code != http.StatusOK || w.Body.String() != tc.body {
				t.Fatalf("status %d body %q, want 200 %q", w.Code, w.Body.String(), tc.body)
			}
			assertDeadline(t, w.deadlines, before.Add(fileTimeout), after.Add(fileTimeout))
		})
	}

	t.Run("home keeps global deadline", func(t *testing.T) {
		w := &writeDeadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
		if w.Code != http.StatusOK {
			t.Fatalf("status %d", w.Code)
		}
		if len(w.deadlines) != 0 {
			t.Fatalf("SetWriteDeadline called %d times on /, want 0", len(w.deadlines))
		}
		if !strings.Contains(w.Body.String(), "progressive web app") {
			t.Fatalf("home body missing marker: %q", w.Body.String())
		}
	})
}

func TestCORS(t *testing.T) {
	const permitted = "https://app.site.com"
	const other = "https://evil.example.com"

	t.Run("empty origins no CORS", func(t *testing.T) {
		h := newTestHandler()
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Origin", permitted)
		h.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("status %d", rr.Code)
		}
		if acao := rr.Header().Get("Access-Control-Allow-Origin"); acao != "" {
			t.Fatalf("unexpected ACAO %q", acao)
		}
	})

	t.Run("permitted origin on app", func(t *testing.T) {
		h := newTestHandler(permitted, "https://hda.site.com")
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Origin", permitted)
		h.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("status %d", rr.Code)
		}
		if acao := rr.Header().Get("Access-Control-Allow-Origin"); acao != permitted {
			t.Fatalf("ACAO %q", acao)
		}
	})

	t.Run("non-permitted origin on app", func(t *testing.T) {
		h := newTestHandler(permitted)
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Origin", other)
		h.ServeHTTP(rr, req)
		if acao := rr.Header().Get("Access-Control-Allow-Origin"); acao != "" {
			t.Fatalf("unexpected ACAO %q", acao)
		}
	})

	t.Run("no Origin header still OK", func(t *testing.T) {
		h := newTestHandler(permitted)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("status %d", rr.Code)
		}
	})

	t.Run("static and media unaffected by CORS", func(t *testing.T) {
		h := newTestHandler(permitted)
		for _, path := range []string{"/static/hello.txt", "/media/pic.txt"} {
			rr := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("Origin", permitted)
			h.ServeHTTP(rr, req)
			if rr.Code != http.StatusOK {
				t.Fatalf("%s status %d", path, rr.Code)
			}
			if acao := rr.Header().Get("Access-Control-Allow-Origin"); acao != "" {
				t.Fatalf("%s unexpected ACAO %q", path, acao)
			}
		}
	})

	t.Run("OPTIONS preflight permitted", func(t *testing.T) {
		h := newTestHandler(permitted)
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodOptions, "/", nil)
		req.Header.Set("Origin", permitted)
		req.Header.Set("Access-Control-Request-Method", "GET")
		req.Header.Set("Access-Control-Request-Headers", "hx-request,content-type")
		h.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("preflight status %d", rr.Code)
		}
		if acao := rr.Header().Get("Access-Control-Allow-Origin"); acao != permitted {
			t.Fatalf("ACAO %q", acao)
		}
		allowMeth := rr.Header().Get("Access-Control-Allow-Methods")
		if !strings.Contains(strings.ToUpper(allowMeth), "GET") {
			t.Fatalf("Allow-Methods %q", allowMeth)
		}
		allowHdr := strings.ToLower(rr.Header().Get("Access-Control-Allow-Headers"))
		if !strings.Contains(allowHdr, "hx-request") || !strings.Contains(allowHdr, "content-type") {
			t.Fatalf("Allow-Headers %q", allowHdr)
		}
	})

	t.Run("OPTIONS preflight rejected origin", func(t *testing.T) {
		h := newTestHandler(permitted)
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodOptions, "/", nil)
		req.Header.Set("Origin", other)
		req.Header.Set("Access-Control-Request-Method", "GET")
		h.ServeHTTP(rr, req)
		if acao := rr.Header().Get("Access-Control-Allow-Origin"); acao != "" {
			t.Fatalf("unexpected ACAO %q", acao)
		}
		if am := rr.Header().Get("Access-Control-Allow-Methods"); am != "" {
			t.Fatalf("unexpected Allow-Methods %q", am)
		}
	})

	t.Run("static and media preflight have no CORS", func(t *testing.T) {
		h := newTestHandler(permitted)
		for _, path := range []string{"/static/hello.txt", "/media/pic.txt"} {
			rr := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodOptions, path, nil)
			req.Header.Set("Origin", permitted)
			req.Header.Set("Access-Control-Request-Method", "GET")
			h.ServeHTTP(rr, req)
			if acao := rr.Header().Get("Access-Control-Allow-Origin"); acao != "" {
				t.Fatalf("%s unexpected ACAO %q", path, acao)
			}
			if am := rr.Header().Get("Access-Control-Allow-Methods"); am != "" {
				t.Fatalf("%s unexpected Allow-Methods %q", path, am)
			}
		}
	})
}

func TestRecoverer(t *testing.T) {
	// Same-package constructor yields the mux without requiring the public
	// New seam to expose *chi.Mux.
	s, m := testFS()
	mux := newApp(s, m, nil)
	mux.Get("/__panic", func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})

	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/__panic", nil))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("want recovered 500, got %d", rr.Code)
	}
}

func TestCompressionGzip(t *testing.T) {
	const permitted = "https://app.site.com"
	h := newTestHandler(permitted)

	// Static .js sets Content-Type before write, so Chi Compress can gzip it.
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/static/app.js", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d", rr.Code)
	}
	if ce := rr.Header().Get("Content-Encoding"); ce != "gzip" {
		t.Fatalf("Content-Encoding %q, want gzip", ce)
	}
	gr, err := gzip.NewReader(rr.Body)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(gr)
	if err != nil {
		t.Fatal(err)
	}
	if err := gr.Close(); err != nil {
		t.Fatal(err)
	}
	if string(body) != "console.log(1)" {
		t.Fatalf("body %q", body)
	}

	// Home HTML with permitted Origin + gzip: 200, exact ACAO, gzip body.
	rr = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", permitted)
	req.Header.Set("Accept-Encoding", "gzip")
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("home gzip status %d", rr.Code)
	}
	if acao := rr.Header().Get("Access-Control-Allow-Origin"); acao != permitted {
		t.Fatalf("home gzip ACAO %q", acao)
	}
	if ce := rr.Header().Get("Content-Encoding"); ce != "gzip" {
		t.Fatalf("home Content-Encoding %q, want gzip", ce)
	}
	gr, err = gzip.NewReader(rr.Body)
	if err != nil {
		t.Fatal(err)
	}
	homeBody, err := io.ReadAll(gr)
	if err != nil {
		t.Fatal(err)
	}
	if err := gr.Close(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(homeBody), "progressive web app") {
		t.Fatalf("gzip home missing marker: %q", homeBody)
	}

	// Brotli-only client: must not require br success.
	rr = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "br")
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d", rr.Code)
	}
	if ce := rr.Header().Get("Content-Encoding"); ce == "br" {
		t.Fatalf("Brotli must not be configured, got Content-Encoding=br")
	}
}

func assertSecurityHeaders(t *testing.T, rr *httptest.ResponseRecorder) {
	t.Helper()
	const wantCSP = "default-src 'self'; script-src 'self' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'"
	if got := rr.Header().Get("Content-Security-Policy"); got != wantCSP {
		t.Fatalf("Content-Security-Policy %q, want %q", got, wantCSP)
	}
	if got := rr.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options %q, want nosniff", got)
	}
	if got := rr.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Fatalf("X-Frame-Options %q, want DENY", got)
	}
	if got := rr.Header().Get("Referrer-Policy"); got != "strict-origin-when-cross-origin" {
		t.Fatalf("Referrer-Policy %q, want strict-origin-when-cross-origin", got)
	}
}

func TestSecurityHeaders(t *testing.T) {
	h := newTestHandler()

	for _, tc := range []struct {
		path string
		want int
	}{
		{"/", http.StatusOK},
		{"/static/hello.txt", http.StatusOK},
		{"/media/pic.txt", http.StatusOK},
		{"/nope", http.StatusNotFound},
		{"/static/missing.txt", http.StatusNotFound},
	} {
		t.Run(tc.path, func(t *testing.T) {
			rr := httptest.NewRecorder()
			h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rr.Code != tc.want {
				t.Fatalf("status %d, want %d (body %q)", rr.Code, tc.want, rr.Body.String())
			}
			assertSecurityHeaders(t, rr)
		})
	}

	t.Run("recovered panic", func(t *testing.T) {
		s, m := testFS()
		mux := newApp(s, m, nil)
		mux.Get("/__panic", func(http.ResponseWriter, *http.Request) {
			panic("boom")
		})
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/__panic", nil))
		if rr.Code != http.StatusInternalServerError {
			t.Fatalf("want recovered 500, got %d", rr.Code)
		}
		assertSecurityHeaders(t, rr)
	})
}

func TestHomeServesLocalScriptsOnly(t *testing.T) {
	staticFS := os.DirFS(filepath.Join("..", "..", "static"))
	h := New(staticFS, fstest.MapFS{}, nil)

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d body %q", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if strings.Contains(body, "cdn.jsdelivr.net") {
		t.Fatalf("home body still references CDN script: %q", body)
	}
	if strings.Contains(body, "get_useragent.js") {
		t.Fatalf("home body still references missing get_useragent.js: %q", body)
	}

	scriptTag := regexp.MustCompile(`(?is)<script\b[^>]*>`)
	srcAttr := regexp.MustCompile(`(?is)\bsrc\s*=\s*["']([^"']+)["']`)
	tags := scriptTag.FindAllString(body, -1)
	if len(tags) == 0 {
		t.Fatalf("home body has no script tags: %q", body)
	}
	seen := map[string]bool{}
	for _, tag := range tags {
		m := srcAttr.FindStringSubmatch(tag)
		if len(m) < 2 || m[1] == "" {
			t.Fatalf("inline script tag without src: %q", tag)
		}
		src := m[1]
		if !strings.HasPrefix(src, "/static/") || strings.Contains(src, "://") {
			t.Fatalf("script src %q is not a self-hosted /static/ path", src)
		}
		seen[src] = true

		srr := httptest.NewRecorder()
		h.ServeHTTP(srr, httptest.NewRequest(http.MethodGet, src, nil))
		if srr.Code != http.StatusOK {
			t.Fatalf("GET %s status %d, want 200", src, srr.Code)
		}
		if ct := srr.Header().Get("Content-Type"); ct != "application/javascript" {
			t.Fatalf("GET %s Content-Type %q, want application/javascript", src, ct)
		}
	}
	for _, want := range []string{
		"/static/datastar.js",
		"/static/sw-register.js",
		"/static/pwa-install.js",
	} {
		if !seen[want] {
			t.Fatalf("home body missing script src %q (seen %v): %q", want, seen, body)
		}
	}

	srr := httptest.NewRecorder()
	h.ServeHTTP(srr, httptest.NewRequest(http.MethodGet, "/static/sw.js", nil))
	if srr.Code != http.StatusOK {
		t.Fatalf("GET /static/sw.js status %d, want 200", srr.Code)
	}
	if ct := srr.Header().Get("Content-Type"); ct != "application/javascript" {
		t.Fatalf("GET /static/sw.js Content-Type %q, want application/javascript", ct)
	}

	orr := httptest.NewRecorder()
	h.ServeHTTP(orr, httptest.NewRequest(http.MethodGet, "/static/offline.html", nil))
	if orr.Code != http.StatusOK {
		t.Fatalf("GET /static/offline.html status %d, want 200", orr.Code)
	}
	offline := orr.Body.String()
	if strings.Contains(offline, "cdn.jsdelivr") {
		t.Fatalf("offline.html still references cdn.jsdelivr: %q", offline)
	}
	for _, rel := range []string{`="static/`, `="media/`, `="../media/`} {
		if strings.Contains(offline, rel) {
			t.Fatalf("offline.html has relative asset path %q: %q", rel, offline)
		}
	}
}
