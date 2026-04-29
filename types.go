package jina

// envelope is Jina's standard response wrapper. Every endpoint returns
// {"code": int, "status": int, "data": <T>, "meta": {...}}. We only
// look at `data`; `code`/`status`/`meta` are surface-level metadata
// the host doesn't need.
type envelope[T any] struct {
	Code int `json:"code"`
	Data T   `json:"data"`
}

// SearchResult is a single SERP entry returned by Search and
// site-restricted searches (SearchArxiv / SearchSSRN). Field set is
// the union across endpoints; absent fields are zero-valued.
//
// Content is the markdown body of the page, present when the search
// was made with the default (`X-Respond-With` unset) — i.e. Jina did
// the read-and-summarise dance for us. With `X-Respond-With: no-content`
// it will be empty and the caller is expected to follow up with Read
// for the URLs they care about.
type SearchResult struct {
	Title       string `json:"title,omitempty"`
	URL         string `json:"url,omitempty"`
	Description string `json:"description,omitempty"`
	Content     string `json:"content,omitempty"`
	Date        string `json:"date,omitempty"`
	Favicon     string `json:"favicon,omitempty"`
}

// ReadResult is the structured payload returned by Read for a single
// URL. Content is markdown by default; switch the engine via
// ReadOptions for HTML / text / screenshot variants.
//
// Usage tracks how many tokens the response consumed against the
// caller's API key, exposed so hosts can attribute spend per turn.
type ReadResult struct {
	Title       string     `json:"title,omitempty"`
	Description string     `json:"description,omitempty"`
	URL         string     `json:"url,omitempty"`
	Content     string     `json:"content,omitempty"`
	Usage       *ReadUsage `json:"usage,omitempty"`
}

// ReadUsage is the token-accounting block returned by the Reader API.
type ReadUsage struct {
	Tokens int `json:"tokens,omitempty"`
}
