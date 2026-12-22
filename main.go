package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/jrswab/go-htmx-forge/config"
	"github.com/jrswab/go-htmx-forge/internal/httpapp"
)

// To include dot (hidden) files use static/*
//
//go:embed static
var static embed.FS

// @anchor:main:lifecycle flags, config, logging, FS rooting, listener
func main() {
	var (
		port    = ":80"
		isLocal = flag.Bool("l", false, "set local development variables")
	)

	flag.Parse()

	if *isLocal {
		port = ":3000"
	}

	file, err := openLogFile("logs/site.log")
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer func() { _ = file.Close() }()

	// Set the output of the log package to the log file
	log.SetOutput(file)

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		// log output is the file now; print to stderr too so the operator sees it.
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		log.Fatalf("config: %v", err)
	}

	// Root filesystems outside request-serving composition.
	staticFS, err := fs.Sub(static, "static")
	if err != nil {
		log.Fatal(err)
	}
	mediaFS := os.DirFS("media")

	handler := httpapp.New(staticFS, mediaFS, cfg.CORSAllowedOrigins)

	srv := newServer(port, handler)
	log.Printf("Starting server on port %s", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

// newServer builds the HTTP listener with request deadlines and size limits so
// slow or oversized clients cannot pin connections or exhaust memory.
func newServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
}

// openLogFile creates the parent directory if needed, then opens/creates the log
// file. It forces effective modes (dir 0755, file 0640) so umask and
// pre-existing permissions cannot widen or narrow them.
func openLogFile(path string) (*os.File, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
		if err := os.Chmod(dir, 0o755); err != nil {
			return nil, err
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
	if err != nil {
		return nil, err
	}
	if err := f.Chmod(0o640); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}
