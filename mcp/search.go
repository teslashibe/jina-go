package jinamcp

import (
	"context"

	"github.com/teslashibe/mcptool"

	jina "github.com/teslashibe/jina-go"
)

// SearchWebInput is the typed input for jina_search_web.
type SearchWebInput struct {
	Query      string `json:"query" jsonschema:"description=natural-language search query (e.g. 'Fed rate decision March 2026' or 'Lakers injury report'),required"`
	Count      int    `json:"count,omitempty" jsonschema:"description=max results to return,minimum=1,maximum=20,default=5"`
	Country    string `json:"country,omitempty" jsonschema:"description=two-letter country code biasing results (e.g. us, gb, jp)"`
	Language   string `json:"language,omitempty" jsonschema:"description=two-letter language code (e.g. en, es)"`
	Page       int    `json:"page,omitempty" jsonschema:"description=1-indexed page offset for pagination,minimum=1"`
	NoContent  bool   `json:"no_content,omitempty" jsonschema:"description=skip per-result page bodies (~10x smaller response). Pair with jina_read_url for picks you want to read in full."`
	NoCache    bool   `json:"no_cache,omitempty" jsonschema:"description=force a fresh fetch (slower; use for breaking news)"`
	SiteFilter string `json:"site_filter,omitempty" jsonschema:"description=restrict results to a single domain (e.g. bloomberg.com)"`
}

// SearchArxivInput is the typed input for jina_search_arxiv.
type SearchArxivInput struct {
	Query     string `json:"query" jsonschema:"description=research-grade query (e.g. 'transformer scaling laws' or 'mechanism design auctions'),required"`
	Count     int    `json:"count,omitempty" jsonschema:"description=max preprints to return,minimum=1,maximum=20,default=5"`
	NoContent bool   `json:"no_content,omitempty" jsonschema:"description=skip per-result abstracts (smaller response)"`
}

// SearchSSRNInput is the typed input for jina_search_ssrn.
type SearchSSRNInput struct {
	Query     string `json:"query" jsonschema:"description=finance / econ / political-science / law query (e.g. 'monetary policy transmission' or 'electoral forecasting'),required"`
	Count     int    `json:"count,omitempty" jsonschema:"description=max papers to return,minimum=1,maximum=20,default=5"`
	NoContent bool   `json:"no_content,omitempty" jsonschema:"description=skip per-result abstracts (smaller response)"`
}

func searchWeb(ctx context.Context, c *jina.Client, in SearchWebInput) (any, error) {
	limit := in.Count
	if limit <= 0 {
		limit = 5
	}
	results, err := c.Search(ctx, in.Query, jina.SearchOptions{
		Country:   in.Country,
		Language:  in.Language,
		Num:       limit,
		Page:      in.Page,
		Site:      in.SiteFilter,
		NoContent: in.NoContent,
		NoCache:   in.NoCache,
	})
	if err != nil {
		return nil, err
	}
	return mcptool.PageOf(results, "", limit), nil
}

func searchArxiv(ctx context.Context, c *jina.Client, in SearchArxivInput) (any, error) {
	limit := in.Count
	if limit <= 0 {
		limit = 5
	}
	results, err := c.SearchArxiv(ctx, in.Query, jina.SearchOptions{
		Num:       limit,
		NoContent: in.NoContent,
	})
	if err != nil {
		return nil, err
	}
	return mcptool.PageOf(results, "", limit), nil
}

func searchSSRN(ctx context.Context, c *jina.Client, in SearchSSRNInput) (any, error) {
	limit := in.Count
	if limit <= 0 {
		limit = 5
	}
	results, err := c.SearchSSRN(ctx, in.Query, jina.SearchOptions{
		Num:       limit,
		NoContent: in.NoContent,
	})
	if err != nil {
		return nil, err
	}
	return mcptool.PageOf(results, "", limit), nil
}

var searchTools = []mcptool.Tool{
	mcptool.Define[*jina.Client, SearchWebInput](
		"jina_search_web",
		"Web search via Jina; returns ranked URLs + per-result markdown. Use for news, current events, and general research.",
		"Search",
		searchWeb,
	),
	mcptool.Define[*jina.Client, SearchArxivInput](
		"jina_search_arxiv",
		"Search arxiv.org preprints via Jina. Use for AI/ML/physics/math research backing a thesis.",
		"SearchArxiv",
		searchArxiv,
	),
	mcptool.Define[*jina.Client, SearchSSRNInput](
		"jina_search_ssrn",
		"Search SSRN working papers via Jina. Use for finance/economics/political-science/law research backing a thesis.",
		"SearchSSRN",
		searchSSRN,
	),
}
