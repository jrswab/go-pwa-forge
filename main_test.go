package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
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

func TestOpenLogFile_PermissionsRegardlessOfUmask(t *testing.T) {
	for _, umask := range []int{0, 0o077} {
		t.Run(fmt.Sprintf("umask_%03o", umask), func(t *testing.T) {
			old := syscall.Umask(umask)
			defer syscall.Umask(old)

			root := t.TempDir()
			dir := filepath.Join(root, "logs")
			path := filepath.Join(dir, "site.log")

			f, err := openLogFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := f.Close(); err != nil {
				t.Fatal(err)
			}

			fi, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := fi.Mode().Perm(); got != 0o640 {
				t.Fatalf("log file mode = %04o, want 0640", got)
			}

			di, err := os.Stat(dir)
			if err != nil {
				t.Fatal(err)
			}
			if got := di.Mode().Perm(); got != 0o755 {
				t.Fatalf("log dir mode = %04o, want 0755", got)
			}
		})
	}
}

func TestOpenLogFile_TightensPreexistingPermissions(t *testing.T) {
	old := syscall.Umask(0)
	defer syscall.Umask(old)

	root := t.TempDir()
	dir := filepath.Join(root, "logs")
	if err := os.MkdirAll(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "site.log")
	if err := os.WriteFile(path, []byte("existing\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o666); err != nil {
		t.Fatal(err)
	}

	f, err := openLogFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := fi.Mode().Perm(); got != 0o640 {
		t.Fatalf("log file mode = %04o, want 0640", got)
	}
	di, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := di.Mode().Perm(); got != 0o755 {
		t.Fatalf("log dir mode = %04o, want 0755", got)
	}
}

func TestParseListenAddr(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "default", args: nil, want: ":80"},
		{name: "local flag", args: []string{"-l"}, want: ":3000"},
		{name: "addr override", args: []string{"-addr", "127.0.0.1:8080"}, want: "127.0.0.1:8080"},
		{name: "explicit addr wins over -l", args: []string{"-l", "-addr", "127.0.0.1:8080"}, want: "127.0.0.1:8080"},
		{name: "order independent", args: []string{"-addr", "127.0.0.1:8080", "-l"}, want: "127.0.0.1:8080"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseListenAddr(tt.args)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("parseListenAddr(%q) = %q, want %q", tt.args, got, tt.want)
			}
		})
	}
}

func TestParseListenAddr_Errors(t *testing.T) {
	for _, args := range [][]string{{"-addr", ""}, {"-unknown"}} {
		if _, err := parseListenAddr(args); err == nil {
			t.Errorf("parseListenAddr(%q) succeeded, want error", args)
		}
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
