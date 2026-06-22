//go:build unit

package unit

import (
	"context"
	"testing"

	"github.com/neowspack/docxer/pkg/ai"
	"github.com/neowspack/docxer/pkg/mcp"
	"github.com/neowspack/docxer/pkg/registry"
	coretypes "github.com/neowspack/docxer/core/types"
)

func TestMCPServerNew(t *testing.T) {
	dir := t.TempDir()
	cfg := coretypes.Config{DataDir: dir, CacheSize: 5}
	reg := registry.New(cfg)
	if err := reg.Init(); err != nil {
		t.Fatalf("registry.Init failed: %v", err)
	}

	aiCfg := coretypes.AIConfig{
		BaseURL: "https://example.com/api",
		Model:   "test-model",
		APIKey:  "test-key",
	}
	aiClient := ai.New(aiCfg)
	ctx := context.Background()

	srv := mcp.New(reg, aiClient, ctx)
	if srv == nil {
		t.Fatal("mcp.New returned nil")
	}
}

func TestMCPServerNewNilAI(t *testing.T) {
	dir := t.TempDir()
	cfg := coretypes.Config{DataDir: dir, CacheSize: 5}
	reg := registry.New(cfg)
	if err := reg.Init(); err != nil {
		t.Fatalf("registry.Init failed: %v", err)
	}

	ctx := context.Background()
	srv := mcp.New(reg, nil, ctx)
	if srv == nil {
		t.Fatal("mcp.New with nil AI returned nil")
	}
}

func TestMCPServerNewNilCtx(t *testing.T) {
	dir := t.TempDir()
	cfg := coretypes.Config{DataDir: dir, CacheSize: 5}
	reg := registry.New(cfg)
	if err := reg.Init(); err != nil {
		t.Fatalf("registry.Init failed: %v", err)
	}

	aiCfg := coretypes.AIConfig{
		BaseURL: "https://example.com/api",
		Model:   "test-model",
		APIKey:  "test-key",
	}
	aiClient := ai.New(aiCfg)

	srv := mcp.New(reg, aiClient, nil)
	if srv == nil {
		t.Fatal("mcp.New with nil ctx returned nil")
	}
}

func TestMCPServerNewNilReg(t *testing.T) {
	aiCfg := coretypes.AIConfig{
		BaseURL: "https://example.com/api",
		Model:   "test-model",
		APIKey:  "test-key",
	}
	aiClient := ai.New(aiCfg)
	ctx := context.Background()

	srv := mcp.New(nil, aiClient, ctx)
	if srv == nil {
		t.Fatal("mcp.New with nil reg returned nil")
	}
}
