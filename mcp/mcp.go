// Package jinamcp exposes the github.com/teslashibe/jina-go client as
// a set of MCP (Model Context Protocol) tools backed by a single
// mcptool.Provider. Mounted into a host application identically to
// polymarket-go/mcp, x-go/mcp, etc.
//
// Tools registered:
//
//   - jina_search_web      — full-web SERP via s.jina.ai
//   - jina_search_arxiv    — arxiv-restricted SERP
//   - jina_search_ssrn     — ssrn-restricted SERP
//   - jina_read_url        — single-URL → markdown via r.jina.ai
//
// The host wires the platform binding once with a single shared
// *jina.Client (Jina is auth-by-API-key, not per-user). Cost is paid
// against the API key's account regardless of which user triggered the
// tool, so production hosts should rate-limit per user themselves.
package jinamcp

import (
	"github.com/teslashibe/mcptool"
)

// Provider implements mcptool.Provider for jina-go. Zero value is
// ready to use.
type Provider struct{}

// Platform returns "jina". Tool names are prefixed accordingly.
func (Provider) Platform() string { return "jina" }

// Tools returns every jina_* tool exposed by this provider.
func (Provider) Tools() []mcptool.Tool {
	out := make([]mcptool.Tool, 0, len(searchTools)+len(readTools))
	out = append(out, searchTools...)
	out = append(out, readTools...)
	return out
}
