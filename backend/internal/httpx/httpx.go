// Package httpx provides the shared handler wrapper: it measures execution
// time, injects "time_ns" into every response and renders errors uniformly.
package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

// Meta is embedded in every response body to carry the execution time.
type Meta struct {
	TimeNS string `json:"time_ns"`
}

func (m *Meta) setTime(ns int64) { m.TimeNS = strconv.FormatInt(ns, 10) }

// Timed is implemented by any struct embedding Meta.
type Timed interface{ setTime(ns int64) }

// HandlerFunc returns the HTTP status and a response body, or an error.
type HandlerFunc func(r *http.Request) (status int, body Timed, err error)

// APIError is an error carrying an HTTP status and a client-safe message.
type APIError struct {
	Status     int
	Message    string
	RetryAfter int // seconds; sent as Retry-After when > 0
}

func (e *APIError) Error() string { return e.Message }

func BadRequest(msg string) *APIError { return &APIError{Status: http.StatusBadRequest, Message: msg} }
func NotFound(msg string) *APIError   { return &APIError{Status: http.StatusNotFound, Message: msg} }
func Conflict(msg string) *APIError   { return &APIError{Status: http.StatusConflict, Message: msg} }

func TooManyRequests(retryAfter int) *APIError {
	return &APIError{
		Status:     http.StatusTooManyRequests,
		Message:    "rate limit exceeded, slow down location updates for this vehicle",
		RetryAfter: retryAfter,
	}
}

type errorBody struct {
	Meta
	Error string `json:"error"`
}

// Wrap times fn from start to finish and writes its JSON response.
func Wrap(fn HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		status, body, err := fn(r)
		if err != nil {
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				slog.Error("request failed", "path", r.URL.Path, "err", err)
				apiErr = &APIError{Status: http.StatusInternalServerError, Message: "internal server error"}
			}
			if apiErr.RetryAfter > 0 {
				w.Header().Set("Retry-After", strconv.Itoa(apiErr.RetryAfter))
			}
			eb := &errorBody{Error: apiErr.Message}
			eb.setTime(time.Since(start).Nanoseconds())
			write(w, apiErr.Status, eb)
			return
		}
		body.setTime(time.Since(start).Nanoseconds())
		write(w, status, body)
	}
}

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encode response", "err", err)
	}
}

// DecodeJSON strictly decodes a request body (max 1 MiB) into dst.
func DecodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	if err := dec.Decode(dst); err != nil {
		return BadRequest("invalid JSON body: " + err.Error())
	}
	return nil
}

// ParsePage reads ?limit and ?offset. Limits above maxLimit are clamped.
func ParsePage(r *http.Request, defLimit, maxLimit int) (limit, offset int, err error) {
	limit = defLimit
	q := r.URL.Query()
	if v := q.Get("limit"); v != "" {
		n, convErr := strconv.Atoi(v)
		if convErr != nil || n < 1 {
			return 0, 0, BadRequest("limit must be a positive integer")
		}
		limit = min(n, maxLimit)
	}
	if v := q.Get("offset"); v != "" {
		n, convErr := strconv.Atoi(v)
		if convErr != nil || n < 0 {
			return 0, 0, BadRequest("offset must be a non-negative integer")
		}
		offset = n
	}
	return limit, offset, nil
}

// CORS allows the configured origins ("*" allows any).
func CORS(allowed []string) func(http.Handler) http.Handler {
	set := make(map[string]bool, len(allowed))
	for _, o := range allowed {
		set[o] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if origin := r.Header.Get("Origin"); origin != "" && (set["*"] || set[origin]) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
