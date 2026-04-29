package jina

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewRequiresAPIKey(t *testing.T) {
	_, err := New(Options{APIKey: ""})
	if err == nil {
		t.Fatal("New must reject empty APIKey")
	}
	if !strings.Contains(err.Error(), "APIKey") {
		t.Errorf("error should mention APIKey, got %q", err.Error())
	}
}

func TestNewSetsDefaults(t *testing.T) {
	c, err := New(Options{APIKey: "k"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if c.searchURL != defaultSearchURL {
		t.Errorf("searchURL = %q; want %q", c.searchURL, defaultSearchURL)
	}
	if c.readURL != defaultReadURL {
		t.Errorf("readURL = %q; want %q", c.readURL, defaultReadURL)
	}
	if c.httpc == nil {
		t.Error("httpc should default to a non-nil *http.Client")
	}
	if c.userAgent == "" {
		t.Error("userAgent should default to a non-empty string")
	}
}

// roundTrip swaps the default transport with one that captures the
// outbound request and returns a canned response. Lets us assert
// header contents without needing a live HTTP server.
type captureTransport struct {
	req  *http.Request
	body string
	resp *http.Response
}

func (c *captureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	c.req = r
	if r.Body != nil {
		buf := make([]byte, 4096)
		n, _ := r.Body.Read(buf)
		c.body = string(buf[:n])
	}
	return c.resp, nil
}

func newClientWithTransport(t *testing.T, status int, respBody string) (*Client, *captureTransport) {
	t.Helper()
	tr := &captureTransport{
		resp: &http.Response{
			StatusCode: status,
			Body:       http.NoBody,
			Header:     make(http.Header),
		},
	}
	if respBody != "" {
		tr.resp.Body = mustReader(respBody)
	}
	c, err := New(Options{
		APIKey:     "test-key",
		HTTPClient: &http.Client{Transport: tr},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c, tr
}

func TestSearchSendsAuthAndBody(t *testing.T) {
	c, tr := newClientWithTransport(t, 200, `{"code":200,"data":[{"title":"t","url":"https://e.com","content":"hello"}]}`)
	results, err := c.Search(context.Background(), "fed rate decision", SearchOptions{Num: 3})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if got := tr.req.Header.Get("Authorization"); got != "Bearer test-key" {
		t.Errorf("Authorization = %q; want Bearer test-key", got)
	}
	if got := tr.req.Header.Get("Accept"); got != "application/json" {
		t.Errorf("Accept = %q; want application/json", got)
	}
	if !strings.Contains(tr.body, `"q":"fed rate decision"`) {
		t.Errorf("body missing query, got %q", tr.body)
	}
	if !strings.Contains(tr.body, `"num":3`) {
		t.Errorf("body missing num, got %q", tr.body)
	}
	if len(results) != 1 || results[0].URL != "https://e.com" {
		t.Errorf("unexpected results: %+v", results)
	}
}

func TestSearchSiteSetsXSiteHeader(t *testing.T) {
	c, tr := newClientWithTransport(t, 200, `{"code":200,"data":[]}`)
	_, err := c.SearchArxiv(context.Background(), "transformers", SearchOptions{})
	if err != nil {
		t.Fatalf("SearchArxiv: %v", err)
	}
	if got := tr.req.Header.Get("X-Site"); got != "https://arxiv.org" {
		t.Errorf("X-Site = %q; want https://arxiv.org", got)
	}
}

func TestSearchNoContentSetsRespondWithHeader(t *testing.T) {
	c, tr := newClientWithTransport(t, 200, `{"code":200,"data":[]}`)
	_, err := c.Search(context.Background(), "x", SearchOptions{NoContent: true})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if got := tr.req.Header.Get("X-Respond-With"); got != "no-content" {
		t.Errorf("X-Respond-With = %q; want no-content", got)
	}
}

func TestSearchEmptyQueryRejected(t *testing.T) {
	c, _ := newClientWithTransport(t, 200, `{"code":200,"data":[]}`)
	_, err := c.Search(context.Background(), "   ", SearchOptions{})
	if err == nil {
		t.Fatal("empty query should error before HTTP")
	}
}

func TestReadSendsURL(t *testing.T) {
	c, tr := newClientWithTransport(t, 200, `{"code":200,"data":{"title":"T","url":"https://e.com","content":"# hi","usage":{"tokens":5}}}`)
	res, err := c.Read(context.Background(), "https://e.com", ReadOptions{Engine: "direct", TimeoutSeconds: 10})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !strings.Contains(tr.body, `"url":"https://e.com"`) {
		t.Errorf("body missing url, got %q", tr.body)
	}
	if got := tr.req.Header.Get("X-Engine"); got != "direct" {
		t.Errorf("X-Engine = %q; want direct", got)
	}
	if got := tr.req.Header.Get("X-Timeout"); got != "10" {
		t.Errorf("X-Timeout = %q; want 10", got)
	}
	if res.Title != "T" || res.Content != "# hi" || res.Usage.Tokens != 5 {
		t.Errorf("unexpected ReadResult: %+v", res)
	}
}

func TestReadAddsHTTPSScheme(t *testing.T) {
	c, tr := newClientWithTransport(t, 200, `{"code":200,"data":{}}`)
	_, err := c.Read(context.Background(), "example.com", ReadOptions{})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !strings.Contains(tr.body, `"url":"https://example.com"`) {
		t.Errorf("body should auto-prepend https://, got %q", tr.body)
	}
}

func TestErrorMappingByStatusCode(t *testing.T) {
	cases := []struct {
		status int
		want   error
	}{
		{401, ErrUnauthorized},
		{403, ErrUnauthorized},
		{429, ErrRateLimited},
		{400, ErrBadRequest},
		{404, ErrBadRequest},
		{500, ErrServerError},
		{503, ErrServerError},
	}
	for _, tc := range cases {
		c, _ := newClientWithTransport(t, tc.status, `{"error":"upstream"}`)
		_, err := c.Search(context.Background(), "q", SearchOptions{})
		if err == nil {
			t.Errorf("status %d should produce an error", tc.status)
			continue
		}
		if !errors.Is(err, tc.want) {
			t.Errorf("status %d: got %v; want errors.Is(%v)", tc.status, err, tc.want)
		}
	}
}

func TestSearchAgainstHTTPTestServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer real-key" {
			http.Error(w, "no auth", http.StatusUnauthorized)
			return
		}
		var body searchPayload
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		if body.Q == "" {
			http.Error(w, "no q", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code": 200,
			"data": []SearchResult{{Title: "T", URL: "https://e.com", Content: "C"}},
		})
	}))
	defer srv.Close()

	c, err := New(Options{APIKey: "real-key", SearchURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	results, err := c.Search(context.Background(), "hello", SearchOptions{})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 1 || results[0].Title != "T" {
		t.Errorf("unexpected results: %+v", results)
	}
}

// mustReader returns an io.ReadCloser around s. Tiny wrapper so test
// table entries stay readable.
func mustReader(s string) *readerCloser { return &readerCloser{r: strings.NewReader(s)} }

type readerCloser struct{ r *strings.Reader }

func (r *readerCloser) Read(p []byte) (int, error) { return r.r.Read(p) }
func (r *readerCloser) Close() error               { return nil }
