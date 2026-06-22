//go:build unit

package unit

import (
	"strings"
	"testing"

	"github.com/neowspack/docxer/pkg/ai"
	"github.com/neowspack/docxer/pkg/types"
)

func TestNewShaderPrompt(t *testing.T) {
	results := []types.SearchResult{
		{Title: "Test Page", URL: "https://example.com", Heading: "Intro", Content: "Some content here", Score: 0.95},
	}
	query := "testing shader prompts"
	output := ai.NewShaderPrompt(results, query)
	if !strings.Contains(output, query) {
		t.Errorf("output should contain query text %q", query)
	}
	if !strings.Contains(output, "Test Page") {
		t.Errorf("output should contain result title")
	}
	if !strings.Contains(output, "0.9500") {
		t.Errorf("output should contain score")
	}
}

func TestNewShaderPromptEmpty(t *testing.T) {
	output := ai.NewShaderPrompt(nil, "empty test")
	if !strings.Contains(output, "empty test") {
		t.Errorf("output should contain query text")
	}
}

func TestNewShaderPromptSingle(t *testing.T) {
	results := []types.SearchResult{
		{Title: "Single", URL: "https://single.com", Heading: "Head", Content: "Single result content", Score: 0.5},
	}
	output := ai.NewShaderPrompt(results, "single query")
	if !strings.Contains(output, "Single result content") {
		t.Errorf("output should contain result content")
	}
}
