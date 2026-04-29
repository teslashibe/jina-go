package jinamcp

import (
	"context"

	"github.com/teslashibe/mcptool"

	jina "github.com/teslashibe/jina-go"
)

// ReadURLInput is the typed input for jina_read_url. Defaults are
// tuned for autotrader use: browser engine for JS-heavy pages,
// markdown output, no link/image summaries.
type ReadURLInput struct {
	URL            string `json:"url" jsonschema:"description=full URL to fetch (https:// is added if missing),required"`
	Engine         string `json:"engine,omitempty" jsonschema:"description=upstream renderer; 'browser' (default best quality)|'direct' (faster)|'cf-browser-rendering' (anti-bot fallback)"`
	TimeoutSeconds int    `json:"timeout_seconds,omitempty" jsonschema:"description=upstream page-load timeout (default 30),minimum=5,maximum=120"`
	NoCache        bool   `json:"no_cache,omitempty" jsonschema:"description=force a fresh fetch (skip Jina's cache)"`
	WithLinks      bool   `json:"with_links,omitempty" jsonschema:"description=append a unique-link summary; useful for follow-the-citation research, costs tokens"`
	TokenBudget    int    `json:"token_budget,omitempty" jsonschema:"description=hard upper bound on response tokens; Jina truncates to fit,minimum=500,maximum=100000"`
}

func readURL(ctx context.Context, c *jina.Client, in ReadURLInput) (any, error) {
	res, err := c.Read(ctx, in.URL, jina.ReadOptions{
		Engine:         in.Engine,
		TimeoutSeconds: in.TimeoutSeconds,
		NoCache:        in.NoCache,
		WithLinks:      in.WithLinks,
		TokenBudget:    in.TokenBudget,
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

var readTools = []mcptool.Tool{
	mcptool.Define[*jina.Client, ReadURLInput](
		"jina_read_url",
		"Fetch a URL via Jina Reader and return clean markdown (server-side JS render, anti-bot, paywall handling).",
		"Read",
		readURL,
	),
}
