package handlers

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

type failComponent struct{}

func (failComponent) Render(ctx context.Context, w io.Writer) error {
	_, _ = w.Write([]byte("partial"))
	return errors.New("render boom: /srv/app/views/home/home.templ:42")
}

func TestRender_SuccessWritesStatusAndBody(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	Render(rr, req, templ.Raw("<p>ok</p>"), http.StatusOK)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("Content-Type %q", ct)
	}
	if body := rr.Body.String(); body != "<p>ok</p>" {
		t.Fatalf("body %q", body)
	}
}

func TestRender_FailurePreservesIntendedStatus(t *testing.T) {
	// Locked behavior: intended status is committed before render; on failure
	// the error is logged server-side and only a generic message reaches the
	// client, without replacing the already-written status.
	var logged bytes.Buffer
	prevOut := log.Writer()
	prevFlags := log.Flags()
	log.SetOutput(&logged)
	log.SetFlags(0)
	defer func() {
		log.SetOutput(prevOut)
		log.SetFlags(prevFlags)
	}()

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/secret/path", nil)
	Render(rr, req, failComponent{}, http.StatusAccepted)

	if rr.Code != http.StatusAccepted {
		t.Fatalf("intended status must be preserved, got %d", rr.Code)
	}
	body := rr.Body.String()
	if strings.Contains(body, "render boom") {
		t.Fatalf("body leaked internal error text: %q", body)
	}
	if strings.Contains(body, "home.templ") || strings.Contains(body, "/srv/app") {
		t.Fatalf("body leaked internal path text: %q", body)
	}
	if !strings.Contains(body, "internal server error") {
		t.Fatalf("want generic error message in body, got %q", body)
	}
	// partial write from the component may precede the error helper message
	if !strings.Contains(body, "partial") {
		t.Fatalf("want partial component output before error path, got %q", body)
	}
	logText := logged.String()
	if !strings.Contains(logText, "GET") || !strings.Contains(logText, "/secret/path") {
		t.Fatalf("want method and path logged with request context, got %q", logText)
	}
	if !strings.Contains(logText, "render boom") {
		t.Fatalf("want render error logged server-side, got %q", logText)
	}
	if !strings.Contains(logText, "/srv/app/views/home/home.templ:42") {
		t.Fatalf("want internal error detail logged server-side, got %q", logText)
	}
}

func TestRender_FailureLogQuotesPath(t *testing.T) {
	var logged bytes.Buffer
	prevOut := log.Writer()
	prevFlags := log.Flags()
	log.SetOutput(&logged)
	log.SetFlags(0)
	defer func() {
		log.SetOutput(prevOut)
		log.SetFlags(prevFlags)
	}()

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	req.URL.Path = "/secret\nFORGED"
	Render(rr, req, failComponent{}, http.StatusOK)

	logText := logged.String()
	if strings.Contains(logText, "\nFORGED") {
		t.Fatalf("path newline forged a log line: %q", logText)
	}
	if !strings.Contains(logText, `\nFORGED`) {
		t.Fatalf("want quoted path with escaped newline in log, got %q", logText)
	}
}
