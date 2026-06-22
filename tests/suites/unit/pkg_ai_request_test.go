//go:build unit

package unit

import (
	"testing"

	"github.com/neowspack/docxer/pkg/ai"
	"github.com/neowspack/docxer/pkg/types"
)

func TestNewClient(t *testing.T) {
	cfg := types.AIConfig{}
	c := ai.New(cfg)
	if c == nil {
		t.Fatal("New returned nil")
	}
}

func TestClientDefaults(t *testing.T) {
	cfg := types.AIConfig{}
	c := ai.New(cfg)
	if c == nil {
		t.Fatal("New returned nil")
	}
	_, err := c.AnswerGeneralQuery("test", nil, "balanced")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClientNilSafety(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("nil client panicked: %v", r)
		}
	}()
	var c *ai.Client = nil
	_, err := c.AnswerGeneralQuery("test", nil, "balanced")
	if err == nil {
		t.Error("expected error for nil client")
	}
}
