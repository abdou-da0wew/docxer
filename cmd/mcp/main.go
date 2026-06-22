package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/neowspack/docxer/core/config"
	"github.com/neowspack/docxer/core/graceful"
	"github.com/neowspack/docxer/pkg/ai"
	"github.com/neowspack/docxer/pkg/mcp"
	"github.com/neowspack/docxer/pkg/registry"
	"github.com/neowspack/docxer/pkg/types"
)

func main() {
	configPath := flag.String("config", "config/config.json", "Path to config file (legacy)")
	flag.Parse()

	logger := log.New(os.Stderr, "[mcp] ", log.Ltime)

	cfg := loadConfig(*configPath)

	dataDir := cfg.DataDir
	if dataDir == "" {
		dataDir = config.LocalDataDir()
	}

	logger.Printf("Starting MCP server — local data: %s", dataDir)
	logger.Printf("Global doc dir: %s", config.GlobalDocDir())

	ctx := graceful.WatchSignals(context.Background(), logger.Printf)

	// Primary: cfg.DataDir (from merged config, may be legacy ./data/)
	// Extra 1: LocalDataDir() — project-local .doc/data/
	// Extra 2: GlobalDataDir() — user-global ~/.doc/data/
	extraLocal := config.LocalDataDir()
	extraGlobal := config.GlobalDataDir()
	logger.Printf("Data dirs — primary: %s, local: %s, global: %s", dataDir, extraLocal, extraGlobal)

	reg := registry.New(types.Config{
		DataDir:   dataDir,
		CacheSize: cfg.CacheSize,
	}, extraLocal, extraGlobal)
	if err := reg.Init(); err != nil {
		logger.Fatalf("Registry init: %v", err)
	}
	defer reg.Close()

	var aiClient *ai.Client
	if cfg.AI.BaseURL != "" && cfg.AI.Model != "" {
		aiClient = ai.New(types.AIConfig{
			BaseURL:          cfg.AI.BaseURL,
			Model:            cfg.AI.Model,
			APIKey:           cfg.AI.APIKey,
			MaxRetries:       cfg.AI.MaxRetries,
			BatchSize:        cfg.AI.BatchSize,
			Temperature:      cfg.AI.Temperature,
			TopP:             cfg.AI.TopP,
			MaxTokens:        cfg.AI.MaxTokens,
			PresencePenalty:  cfg.AI.PresencePenalty,
			FrequencyPenalty: cfg.AI.FrequencyPenalty,
		})
		logger.Printf("AI client initialized — model: %s", cfg.AI.Model)
	} else {
		logger.Printf("AI client not configured — ai_search tool disabled")
	}

	server := mcp.New(reg, aiClient, ctx)
	logger.Printf("MCP server ready — %d sites loaded", len(reg.ListSites()))

	if err := server.Run(); err != nil {
		logger.Fatalf("MCP server error: %v", err)
	}
}

func loadConfig(path string) *config.Config {
	cfg := config.LoadMerged()

	if cfg.DataDir == "" {
		cfg.DataDir = config.LocalDataDir()
	}
	if cfg.CacheSize <= 0 {
		cfg.CacheSize = 10
	}
	if cfg.AI.BatchSize <= 0 {
		cfg.AI.BatchSize = 5
	}
	if cfg.AI.MaxRetries <= 0 {
		cfg.AI.MaxRetries = 3
	}

	return cfg
}

func init() {
	fmt.Fprint(os.Stderr, `
╔══════════════════════════════════════════════╗
║        NeowsPack Docs Indexer — MCP          ║
║  Connect your AI agent to indexed docs        ║
║  Config: ~/.doc/ + ./.doc/ + config/          ║
╚══════════════════════════════════════════════╝

`)
}
