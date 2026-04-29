package jina

import (
	"errors"
	"fmt"
)

// ErrUnauthorized is returned when the Jina API key is missing,
// invalid, or revoked. Maps naturally onto the "credential_invalid"
// MCP error class in host applications. Wrap with %w to attach
// context.
var ErrUnauthorized = errors.New("jina: unauthorized (check JINA_API_KEY)")

// ErrRateLimited is returned when Jina's RPM/TPM/concurrency cap was
// hit. Hosts should back off and retry; this client deliberately does
// not auto-retry so the caller can decide a strategy that suits the
// surrounding system (e.g. token-bucket vs. exponential).
var ErrRateLimited = errors.New("jina: rate limited")

// ErrBadRequest indicates the request payload was rejected. Usually
// means an empty/malformed query or URL.
var ErrBadRequest = errors.New("jina: bad request")

// ErrServerError is returned for any 5xx response. Indicates a
// transient problem on Jina's side; safe to retry after a short delay.
var ErrServerError = errors.New("jina: server error")

// HTTPError is returned for any unexpected non-2xx response. The
// envelope errors above (ErrUnauthorized, ErrRateLimited, ErrBadRequest,
// ErrServerError) wrap an HTTPError so callers can either type-switch
// for structural detail or use errors.Is against the sentinel. Body
// is capped to 1 KiB to keep panics/logs sane.
type HTTPError struct {
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("jina: http %d: %s", e.StatusCode, e.Body)
}
