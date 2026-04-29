package jina

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Default endpoints. Override via Options for the EU-residency variants
// (eu.s.jina.ai / eu.r.jina.ai) or for self-hosted gateways.
const (
	defaultSearchURL = "https://s.jina.ai/"
	defaultReadURL   = "https://r.jina.ai/"
	defaultTimeout   = 60 * time.Second
)

// maxResponseBody caps the body we read into memory. Jina's reader can
// emit very large markdown blobs (book-length pages) — without a cap
// a single bad URL could OOM a small container. 4 MiB matches Jina's
// own server-side guidance.
const maxResponseBody = 4 << 20

// Options configures Client. APIKey is required.
type Options struct {
	// APIKey is the bearer token. Get one free at
	// https://jina.ai/?sui=apikey. The client refuses to start
	// without a key.
	APIKey string

	// SearchURL overrides the default https://s.jina.ai/ endpoint.
	// Useful for the EU-residency variant (https://eu.s.jina.ai/)
	// or testing against a stub.
	SearchURL string

	// ReadURL overrides the default https://r.jina.ai/ endpoint.
	ReadURL string

	// HTTPClient lets the host inject a custom transport (proxy,
	// instrumented round-tripper, etc.). Defaults to a new
	// *http.Client with a 60s timeout.
	HTTPClient *http.Client

	// UserAgent is sent on every outbound request. Defaults to
	// "jina-go/1.x". Useful for Jina-side rate-limit attribution
	// when sharing a key across services.
	UserAgent string
}

// Client is the public surface. Safe for concurrent use across users —
// every call carries its own bearer + payload, no per-user state lives
// on the struct. Construct via New.
type Client struct {
	apiKey    string
	searchURL string
	readURL   string
	httpc     *http.Client
	userAgent string
}

// New validates opts and returns a ready *Client. Returns an error
// (rather than panicking) so the host application can surface a clean
// message at startup when JINA_API_KEY is missing.
func New(opts Options) (*Client, error) {
	if opts.APIKey == "" {
		return nil, errors.New("jina: APIKey is required (set JINA_API_KEY; free key at https://jina.ai/?sui=apikey)")
	}
	c := &Client{
		apiKey:    opts.APIKey,
		searchURL: opts.SearchURL,
		readURL:   opts.ReadURL,
		httpc:     opts.HTTPClient,
		userAgent: opts.UserAgent,
	}
	if c.searchURL == "" {
		c.searchURL = defaultSearchURL
	}
	if c.readURL == "" {
		c.readURL = defaultReadURL
	}
	if c.httpc == nil {
		c.httpc = &http.Client{Timeout: defaultTimeout}
	}
	if c.userAgent == "" {
		c.userAgent = "jina-go/0.1"
	}
	return c, nil
}

// doJSON issues a JSON POST and unmarshals the response envelope into
// out. Method extracted because Search and Read share the same
// auth/error mechanics — only the URL, payload, and X-* headers vary.
//
// extraHeaders is applied AFTER the canonical headers so callers can
// override Accept etc. only when they really mean to.
func (c *Client) doJSON(ctx context.Context, url string, payload any, extraHeaders map[string]string, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("jina: marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("jina: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	for k, v := range extraHeaders {
		if v == "" {
			continue
		}
		req.Header.Set(k, v)
	}
	resp, err := c.httpc.Do(req)
	if err != nil {
		return fmt.Errorf("jina: http: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody))
	if err != nil {
		return fmt.Errorf("jina: read body: %w", err)
	}

	if resp.StatusCode/100 != 2 {
		// Trim+truncate the error body so logs stay sane while
		// still preserving whatever Jina included for debugging.
		bodyStr := strings.TrimSpace(string(respBody))
		if len(bodyStr) > 1024 {
			bodyStr = bodyStr[:1024] + "…"
		}
		httpErr := &HTTPError{StatusCode: resp.StatusCode, Body: bodyStr}
		switch {
		case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
			return fmt.Errorf("%w: %s", ErrUnauthorized, httpErr.Error())
		case resp.StatusCode == http.StatusTooManyRequests:
			return fmt.Errorf("%w: %s", ErrRateLimited, httpErr.Error())
		case resp.StatusCode >= 400 && resp.StatusCode < 500:
			return fmt.Errorf("%w: %s", ErrBadRequest, httpErr.Error())
		default:
			return fmt.Errorf("%w: %s", ErrServerError, httpErr.Error())
		}
	}

	if out == nil {
		return nil
	}
	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf("jina: decode response: %w", err)
	}
	return nil
}
