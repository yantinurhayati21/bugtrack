package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/yantinurhayati21/bugtrack/backend/internal/domain"
	"github.com/yantinurhayati21/bugtrack/backend/internal/store"
)

// httpError is an error that already knows its HTTP status. Every error
// response has the same shape: {"error": {"code", "message", "fields"?}}.
type httpError struct {
	status  int
	code    string
	message string
}

func (e *httpError) Error() string { return e.message }

func errBadRequest(msg string) error { return &httpError{http.StatusBadRequest, "bad_request", msg} }
func errUnauthorized(msg string) error {
	return &httpError{http.StatusUnauthorized, "unauthorized", msg}
}
func errForbidden(msg string) error { return &httpError{http.StatusForbidden, "forbidden", msg} }

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var he *httpError
	var fe domain.FieldErrors
	var body errorBody
	status := http.StatusInternalServerError

	switch {
	case errors.As(err, &he):
		status, body = he.status, errorBody{Code: he.code, Message: he.message}
	case errors.As(err, &fe):
		status, body = http.StatusUnprocessableEntity, errorBody{Code: "validation_failed", Message: "Some fields are invalid", Fields: fe}
	case errors.Is(err, store.ErrNotFound):
		status, body = http.StatusNotFound, errorBody{Code: "not_found", Message: "Not found"}
	case errors.Is(err, store.ErrConflict):
		status, body = http.StatusConflict, errorBody{Code: "conflict", Message: "Already exists"}
	default:
		s.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
		body = errorBody{Code: "internal", Message: "Something went wrong"}
	}
	writeJSON(w, status, map[string]errorBody{"error": body})
}

// decode reads a JSON body into dst, rejecting unknown fields and bodies over 1 MB.
func decode(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return errBadRequest("Request body is empty")
		}
		return errBadRequest("Invalid JSON: " + err.Error())
	}
	return nil
}

func pathID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	if err != nil || id <= 0 {
		return 0, &httpError{http.StatusNotFound, "not_found", "Not found"}
	}
	return id, nil
}
