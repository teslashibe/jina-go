package jina

import (
	"context"
	"errors"
	"strconv"
	"strings"
)

// ReadOptions tunes a single Read call. All fields are optional —
// the zero value yields Jina's defaults (browser engine, markdown
// output, 30s timeout, GFM enabled).
type ReadOptions struct {
	// Engine controls the upstream renderer:
	//   "browser"            — full Chromium render. Default. Best
	//                           quality on JS-heavy pages.
	//   "direct"             — plain HTTP fetch + parse. ~5x faster
	//                           but blank on SPAs.
	//   "cf-browser-rendering" — experimental Cloudflare path; try
	//                           when "browser" hits anti-bot.
	Engine string

	// TimeoutSeconds caps the upstream page-load wait. Default 30.
	// Lower for time-sensitive autotrader ticks; higher for slow
	// research sites.
	TimeoutSeconds int

	// Format controls the response body shape:
	//   "markdown" (default) — best for LLM consumption.
	//   "html"               — raw HTML, when you need to parse
	//                           further yourself.
	//   "text"               — strip-tags plain text.
	//   "screenshot" / "pageshot" — the Content field becomes a URL
	//                           pointing at a rendered PNG.
	Format string

	// NoCache forces a fresh fetch. Sets X-No-Cache: true.
	NoCache bool

	// WithLinks appends a unique-link summary to the response body
	// (X-With-Links-Summary: true). Useful for "follow the citations"
	// research flows. Adds tokens — turn off for autotrader.
	WithLinks bool

	// WithImages appends a unique-image summary (X-With-Images-Summary:
	// true). Rarely useful for trading; default off.
	WithImages bool

	// TokenBudget caps the number of tokens the response can use
	// (X-Token-Budget). Hard ceiling; Jina truncates to fit. Use it
	// to bound spend on a single call against a hostile site.
	TokenBudget int
}

// Read fetches a URL through Jina's r.jina.ai and returns its
// LLM-friendly representation (markdown by default). Returns
// ErrBadRequest if url is empty or doesn't look like a URL.
func (c *Client) Read(ctx context.Context, url string, opts ReadOptions) (*ReadResult, error) {
	u := strings.TrimSpace(url)
	if u == "" {
		return nil, errors.New("jina: Read: url is required")
	}
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		// Be helpful — autocomplete the scheme rather than failing.
		// Mirrors Jina's own behaviour when you prepend r.jina.ai/
		// to a bare hostname in their playground.
		u = "https://" + u
	}
	payload := struct {
		URL string `json:"url"`
	}{URL: u}

	headers := map[string]string{}
	if opts.Engine != "" {
		headers["X-Engine"] = opts.Engine
	}
	if opts.TimeoutSeconds > 0 {
		headers["X-Timeout"] = strconv.Itoa(opts.TimeoutSeconds)
	}
	if opts.Format != "" {
		headers["X-Return-Format"] = opts.Format
	}
	if opts.NoCache {
		headers["X-No-Cache"] = "true"
	}
	if opts.WithLinks {
		headers["X-With-Links-Summary"] = "true"
	}
	if opts.WithImages {
		headers["X-With-Images-Summary"] = "true"
	}
	if opts.TokenBudget > 0 {
		headers["X-Token-Budget"] = strconv.Itoa(opts.TokenBudget)
	}

	var env envelope[*ReadResult]
	if err := c.doJSON(ctx, c.readURL, payload, headers, &env); err != nil {
		return nil, err
	}
	if env.Data == nil {
		return &ReadResult{}, nil
	}
	return env.Data, nil
}
