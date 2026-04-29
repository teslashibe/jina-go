package jinamcp

import (
	"strings"
	"testing"
)

func TestProviderPlatform(t *testing.T) {
	if got := (Provider{}).Platform(); got != "jina" {
		t.Errorf("Platform = %q; want jina", got)
	}
}

func TestProviderToolsExpectedSet(t *testing.T) {
	tools := (Provider{}).Tools()
	want := map[string]bool{
		"jina_search_web":   false,
		"jina_search_arxiv": false,
		"jina_search_ssrn":  false,
		"jina_read_url":     false,
	}
	for _, tool := range tools {
		if _, expected := want[tool.Name]; expected {
			want[tool.Name] = true
		}
	}
	for name, seen := range want {
		if !seen {
			t.Errorf("missing tool %q in Provider.Tools()", name)
		}
	}
}

func TestEveryToolNameIsPrefixed(t *testing.T) {
	for _, tool := range (Provider{}).Tools() {
		if !strings.HasPrefix(tool.Name, "jina_") {
			t.Errorf("tool %q missing jina_ prefix", tool.Name)
		}
		if tool.Description == "" {
			t.Errorf("tool %q has empty description", tool.Name)
		}
		if tool.InputSchema == nil {
			t.Errorf("tool %q has nil InputSchema", tool.Name)
		}
	}
}
