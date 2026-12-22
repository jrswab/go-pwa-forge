package main

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenLogFile_CreatesParentDir(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "logs", "site.log")

	f, err := openLogFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("log file not created: %v", err)
	}
	if _, err := f.WriteString("ok\n"); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestNewServer_SetsTimeoutsAndLimits(t *testing.T) {
	handler := http.NotFoundHandler()
	srv := newServer(":3000", handler)

	if srv.Addr != ":3000" {
		t.Fatalf("Addr = %q, want :3000", srv.Addr)
	}
	if srv.Handler == nil {
		t.Fatal("Handler is nil")
	}
	if srv.ReadHeaderTimeout <= 0 {
		t.Fatalf("ReadHeaderTimeout = %v, want > 0", srv.ReadHeaderTimeout)
	}
	if srv.ReadTimeout <= 0 {
		t.Fatalf("ReadTimeout = %v, want > 0", srv.ReadTimeout)
	}
	if srv.WriteTimeout <= 0 {
		t.Fatalf("WriteTimeout = %v, want > 0", srv.WriteTimeout)
	}
	if srv.IdleTimeout <= 0 {
		t.Fatalf("IdleTimeout = %v, want > 0", srv.IdleTimeout)
	}
	if srv.MaxHeaderBytes <= 0 {
		t.Fatalf("MaxHeaderBytes = %d, want > 0", srv.MaxHeaderBytes)
	}
}
