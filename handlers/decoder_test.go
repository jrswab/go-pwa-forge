package handlers

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type countingReader struct {
	remaining int
	read      int
}

func (c *countingReader) Read(p []byte) (int, error) {
	if c.remaining <= 0 {
		return 0, io.EOF
	}
	if len(p) > c.remaining {
		p = p[:c.remaining]
	}
	for i := range p {
		p[i] = 'a'
	}
	c.remaining -= len(p)
	c.read += len(p)
	return len(p), nil
}

func TestDecodePostRequest_RejectsOverCapWithoutBufferingAll(t *testing.T) {
	const bodySize = 16 << 20 // well over the 1 MiB cap
	cr := &countingReader{remaining: bodySize}
	req, err := http.NewRequest(http.MethodPost, "/", io.NopCloser(cr))
	if err != nil {
		t.Fatal(err)
	}

	var v struct {
		Data string `json:"data"`
	}
	_, err = DecodePostRequest(req, &v)
	if err == nil {
		t.Fatal("expected error for oversized body")
	}
	var maxErr *http.MaxBytesError
	if !errors.As(err, &maxErr) {
		t.Fatalf("expected *http.MaxBytesError, got %T: %v", err, err)
	}
	if cr.read > maxPostBodyBytes+1 {
		t.Fatalf("read %d bytes, want at most %d (body size %d)", cr.read, maxPostBodyBytes+1, bodySize)
	}
	if cr.read >= bodySize {
		t.Fatalf("read full oversized body: %d bytes", cr.read)
	}
}

func TestDecodePostRequest_AcceptsBodyAtCap(t *testing.T) {
	prefix := `{"data":"`
	suffix := `"}`
	payload := prefix + strings.Repeat("a", maxPostBodyBytes-len(prefix)-len(suffix)) + suffix
	if len(payload) != maxPostBodyBytes {
		t.Fatalf("fixture length = %d, want %d", len(payload), maxPostBodyBytes)
	}

	req, err := http.NewRequest(http.MethodPost, "/", strings.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Data string `json:"data"`
	}
	got, err := DecodePostRequest(req, &v)
	if err != nil {
		t.Fatalf("at-cap body rejected: %v", err)
	}
	if len(got.Data) != maxPostBodyBytes-len(prefix)-len(suffix) {
		t.Fatalf("decoded data length = %d", len(got.Data))
	}
}

func TestDecodePostRequest_RejectsBodyOverCap(t *testing.T) {
	prefix := `{"data":"`
	suffix := `"}`
	payload := prefix + strings.Repeat("a", maxPostBodyBytes-len(prefix)-len(suffix)+1) + suffix
	req, err := http.NewRequest(http.MethodPost, "/", strings.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Data string `json:"data"`
	}
	_, err = DecodePostRequest(req, &v)
	if err == nil {
		t.Fatal("expected error for body over cap")
	}
	var maxErr *http.MaxBytesError
	if !errors.As(err, &maxErr) {
		t.Fatalf("expected *http.MaxBytesError, got %T: %v", err, err)
	}
}

func TestDecodePostRequest_RejectsNonPost(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	var v struct{}
	if _, err := DecodePostRequest(req, &v); err == nil {
		t.Fatal("expected error for non-POST")
	}
}
