package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// maxPostBodyBytes caps the request body read by DecodePostRequest at 1 MiB.
const maxPostBodyBytes = 1 << 20

// DecodePostRequest is used to parse post body data and apply it to the struct
// passed into v.
func DecodePostRequest[T any](r *http.Request, v *T) (*T, error) {
	// Ensure this is a POST request
	if r.Method != http.MethodPost {
		return nil, errors.New("method not allowed")
	}

	// Read the request body, capped so an oversized payload fails without
	// buffering the whole body.
	// deliberate: MaxBytesReader is given a nil ResponseWriter because
	// DecodePostRequest has no ResponseWriter parameter. The cap still returns
	// *http.MaxBytesError without buffering the full body; callers that need
	// the server requestTooLarge signal can wrap the body with a
	// ResponseWriter themselves.
	body, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, maxPostBodyBytes))
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Body.Close() }()

	// Check if the body is empty
	if len(body) == 0 {
		return nil, errors.New("request body is empty")
	}

	// Parse the JSON body into reqStruct struct
	if err := json.Unmarshal(body, v); err != nil {
		return nil, err
	}

	return v, nil
}
