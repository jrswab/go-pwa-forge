package main

import (
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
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
	addr, err := parseListenAddr(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "listen address: %v\n", err)
		os.Exit(2)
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

	srv := newServer(addr, handler)
	log.Printf("Starting server on %s", addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

// parseListenAddr resolves the listen address from command-line arguments.
// The default is ":80" for service compatibility; "-l" selects the local
// development address ":3000"; an explicit "-addr <host:port>" always wins
// over "-l", independent of flag order.
func parseListenAddr(args []string) (string, error) {
	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	isLocal := fs.Bool("l", false, "set local development variables")
	addr := fs.String("addr", ":80", "listen address as host:port")
	if err := fs.Parse(args); err != nil {
		return "", err
	}
	explicitAddr := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "addr" {
			explicitAddr = true
		}
	})
	switch {
	case explicitAddr:
		if *addr == "" {
			return "", errors.New("-addr must not be empty")
		}
		return *addr, nil
	case *isLocal:
		return ":3000", nil
	default:
		return *addr, nil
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
