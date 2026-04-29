// Package jina is a minimal Go client for the Jina AI Search Foundation
// HTTP APIs (https://docs.jina.ai), focused on the surface area an LLM
// agent actually needs at runtime: web search and URL→markdown reader.
//
// It is a straight port of the four most useful tools from the official
// jina-ai/MCP TypeScript server (https://github.com/jina-ai/MCP):
//
//   - search_web      — POST https://s.jina.ai/  (full-web SERP)
//   - search_arxiv    — same endpoint, X-Site: https://arxiv.org
//   - search_ssrn     — same endpoint, X-Site: https://www.ssrn.com
//   - read_url        — POST https://r.jina.ai/  (URL → clean markdown)
//
// The 16 other tools the upstream MCP server exposes (image search,
// reranker, embeddings, dedup, screenshot, PDF extraction, query
// expansion, …) are intentionally NOT ported here. They are not on the
// happy path for a trading agent and would bloat the LLM's tool
// inventory. Add them later if and when a concrete need shows up.
//
// Authentication: every request requires a Jina API key passed as a
// bearer token in the Authorization header. Get a free key at
// https://jina.ai/?sui=apikey. The Reader endpoint (`r.jina.ai`) and
// the public-search variant of `s.jina.ai` will technically accept
// unauthenticated requests at a much lower rate limit (20 RPM /
// blocked respectively), but this client requires a key by design so
// production deployments don't silently fall off a cliff under load.
//
// Concurrency: a single *Client is safe to share across goroutines and
// across users. There is no per-user state.
//
// MCP integration: see github.com/teslashibe/jina-go/mcp for the
// mcptool.Provider implementation.
package jina
