package jina

import (
	"context"
	"errors"
	"strings"
)

// SearchOptions tunes a single Search call. All fields are optional.
type SearchOptions struct {
	// Country is a two-letter country code biasing results to that
	// region (gl param). Empty = Jina's default ("us").
	Country string

	// Language is a two-letter language code (hl param). Empty =
	// Jina's default ("en").
	Language string

	// Num caps the number of results in the response. Jina default
	// is 10. Specifying a larger value increases latency and may
	// exclude specialty result types — only set when you really need
	// pagination depth.
	Num int

	// Page is the offset for pagination. Pages are 1-indexed.
	Page int

	// Site restricts results to a single domain. When set, the
	// X-Site header is sent ("https://<Site>"). Used by SearchArxiv
	// and SearchSSRN under the hood; expose it to callers for
	// custom site-restricted searches (e.g. site:bloomberg.com).
	Site string

	// NoContent skips the per-result page body. Cuts response size
	// by ~10x; use when you only need the URL list and will follow
	// up with explicit Read calls. Sets X-Respond-With: no-content.
	NoContent bool

	// NoCache forces a fresh fetch (X-No-Cache: true). Increases
	// latency but matters for breaking-news markets where a cached
	// result might be hours stale.
	NoCache bool
}

// searchPayload is the s.jina.ai request body. Lower-case JSON tags
// match Jina's documented schema exactly.
type searchPayload struct {
	Q        string `json:"q"`
	GL       string `json:"gl,omitempty"`
	HL       string `json:"hl,omitempty"`
	Num      int    `json:"num,omitempty"`
	Page     int    `json:"page,omitempty"`
	Location string `json:"location,omitempty"`
}

// Search runs a web search via https://s.jina.ai/ and returns up to
// SearchOptions.Num results. By default each result includes the page
// content as markdown — set opts.NoContent=true to skip the body and
// save ~10x bandwidth/tokens when you only want URLs.
//
// Returns ErrBadRequest when query is empty.
func (c *Client) Search(ctx context.Context, query string, opts SearchOptions) ([]SearchResult, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, errors.New("jina: Search: query is required")
	}
	payload := searchPayload{
		Q:    q,
		GL:   opts.Country,
		HL:   opts.Language,
		Num:  opts.Num,
		Page: opts.Page,
	}
	headers := map[string]string{}
	if opts.Site != "" {
		headers["X-Site"] = ensureURL(opts.Site)
	}
	if opts.NoContent {
		headers["X-Respond-With"] = "no-content"
	}
	if opts.NoCache {
		headers["X-No-Cache"] = "true"
	}
	var env envelope[[]SearchResult]
	if err := c.doJSON(ctx, c.searchURL, payload, headers, &env); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// SearchArxiv is Search with X-Site pinned to https://arxiv.org. Useful
// for tech / AI / hard-science thesis backing, where arxiv preprints
// move ahead of mainstream press by months.
func (c *Client) SearchArxiv(ctx context.Context, query string, opts SearchOptions) ([]SearchResult, error) {
	opts.Site = "arxiv.org"
	return c.Search(ctx, query, opts)
}

// SearchSSRN is Search with X-Site pinned to https://www.ssrn.com.
// Useful for finance / economics / law / political-science research
// backing — markets like "Will the Fed cut in March" benefit from
// real working papers, not Twitter takes.
func (c *Client) SearchSSRN(ctx context.Context, query string, opts SearchOptions) ([]SearchResult, error) {
	opts.Site = "www.ssrn.com"
	return c.Search(ctx, query, opts)
}

// ensureURL prepends https:// when site is bare (e.g. "arxiv.org").
// Idempotent so callers can pass either form.
func ensureURL(site string) string {
	if strings.HasPrefix(site, "http://") || strings.HasPrefix(site, "https://") {
		return site
	}
	return "https://" + site
}
