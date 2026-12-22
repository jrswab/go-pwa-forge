package handlers

import (
	"log"
	"net/http"

	"github.com/a-h/templ"
)

// renderErrMsg is the only failure text sent to clients; internal error
// detail (templ file paths, cause chains) stays in the server log.
const renderErrMsg = "internal server error"

// Render writes Content-Type and status then the Templ component. On render
// failure the error is logged server-side (with request context) and the
// client receives only a generic message; headers and the intended status
// may already be committed and remain as written.
//
// Content-Type is set before WriteHeader so standard Chi compression can
// classify the response as compressible text/html.
func Render(w http.ResponseWriter, r *http.Request, component templ.Component, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	err := component.Render(r.Context(), w)
	if err != nil {
		log.Printf("%q %q: templ render failed: %v", r.Method, r.URL.Path, err)
		http.Error(w, renderErrMsg, http.StatusInternalServerError)
	}
}
