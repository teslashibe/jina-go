# jina-go

Minimal Go client for the [Jina AI Search Foundation APIs](https://docs.jina.ai),
focused on the four tools an LLM agent actually uses at runtime:

| Tool | Endpoint | Purpose |
|---|---|---|
| `jina_search_web` | `s.jina.ai` | Full-web SERP, ranked, LLM-ready markdown |
| `jina_search_arxiv` | `s.jina.ai` + `X-Site: arxiv.org` | Preprint research |
| `jina_search_ssrn` | `s.jina.ai` + `X-Site: ssrn.com` | Working-paper research |
| `jina_read_url` | `r.jina.ai` | Single-URL → clean markdown (handles JS, anti-bot, paywalls server-side) |

This is a deliberately small subset of the [official jina-ai/MCP](https://github.com/jina-ai/MCP)
TypeScript server (which exposes 20 tools). Image search, embeddings,
reranker, dedup, screenshot, PDF extract, and the parallel/grounding
variants are intentionally omitted — add them when you have a concrete
need, not speculatively.

## Quick start

```go
import (
    jina "github.com/teslashibe/jina-go"
)

c, err := jina.New(jina.Options{APIKey: os.Getenv("JINA_API_KEY")})
if err != nil { /* … */ }

results, err := c.Search(ctx, "Fed rate decision March 2026", jina.SearchOptions{Num: 5})
for _, r := range results {
    fmt.Println(r.Title, r.URL)
}

page, err := c.Read(ctx, "https://example.com/article", jina.ReadOptions{})
fmt.Println(page.Content) // markdown
```

Get a free API key at <https://jina.ai/?sui=apikey>.

## MCP integration

```go
import (
    jina "github.com/teslashibe/jina-go"
    jinamcp "github.com/teslashibe/jina-go/mcp"
)

client, _ := jina.New(jina.Options{APIKey: os.Getenv("JINA_API_KEY")})
provider := jinamcp.Provider{}
for _, tool := range provider.Tools() {
    // register tool with your MCP server, passing client when invoking
}
```

`*jina.Client` is safe to share across goroutines and across users —
there is no per-user state. Cost is paid against the API key's account
regardless of which user triggered a call, so production hosts should
rate-limit per user themselves.

## Errors

| Sentinel | When | Map to |
|---|---|---|
| `ErrUnauthorized` | 401 / 403 | `credential_invalid` |
| `ErrRateLimited` | 429 | back off and retry |
| `ErrBadRequest` | 400, 404 (other 4xx) | LLM should fix the args |
| `ErrServerError` | 5xx | safe to retry after a delay |

All wrap a typed `*HTTPError` with the truncated body.

## Why a thin Go port instead of MCP-proxying `mcp.jina.ai`

For polybot's use case the per-tool surface is tiny and stable, the
auth model is "single bearer token shared across users", and we want
predictable mock-friendly tests. A direct REST client is ~250 lines,
zero new transport deps, and lets every host (Anthropic agent, Claude
Code, OpenAI runtime) use the same in-process tool surface without
running an MCP-client subprocess. If/when we need the rerankers,
embeddings, or PDF extractor, add them as new endpoints here — the
shape is set.

## License

Apache-2.0.
