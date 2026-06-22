package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	coretypes "github.com/neowspack/docxer/core/types"
)

type Config = coretypes.Config
type AIConfig = coretypes.AIConfig
type ServeConfig = coretypes.ServeConfig
type CrawlerConfig = coretypes.CrawlerConfig

func Defaults() *Config {
	return &Config{
		DataDir:   "./data",
		CacheSize: 10,
		AI: AIConfig{
			BaseURL:    "https://opencode.ai/zen/v1/chat/completions",
			Model:      "mimo-v2.5-free",
			APIKey:     "public",
			MaxRetries: 3,
			BatchSize:  5,
		},
		Serve: ServeConfig{
			Host:              "0.0.0.0",
			Port:              8080,
			ReadTimeout:       30 * time.Second,
			ReadHeaderTimeout: 10 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
		Crawler: CrawlerConfig{
			Concurrency: 4,
			DelayMs:     200,
			TimeoutSec:  30,
			UserAgent:   "Docxer/2.0",
		},
	}
}

func GlobalDocDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", ".doc")
	}
	return filepath.Join(home, ".doc")
}

func LocalDocDir() string {
	return ".doc"
}

func GlobalDataDir() string {
	return filepath.Join(GlobalDocDir(), "data")
}

func LocalDataDir() string {
	return filepath.Join(LocalDocDir(), "data")
}

func GlobalConfigPath() string {
	return filepath.Join(GlobalDocDir(), "config.json")
}

func LocalConfigPath() string {
	return filepath.Join(LocalDocDir(), "config.json")
}

func Load(path string) (*Config, error) {
	cfg := Defaults()

	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve config path: %w", err)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return applyEnvOverrides(cfg), nil
		}
		return nil, fmt.Errorf("read config file: %w", err)
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}

	return applyEnvOverrides(cfg), nil
}

func LoadMerged() *Config {
	cfg := Defaults()

	loadFileInto(GlobalConfigPath(), cfg)
	loadFileInto(LocalConfigPath(), cfg)
	loadFileInto("config/config.json", cfg)

	return applyEnvOverrides(cfg)
}

func loadFileInto(path string, target *Config) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var partial Config
	if err := json.Unmarshal(data, &partial); err != nil {
		return
	}
	Merge(target, &partial)
}

func Merge(base, override *Config) *Config {
	if override == nil {
		return base
	}
	if base == nil {
		return override
	}

	if override.DataDir != "" {
		base.DataDir = override.DataDir
	}
	if override.CacheSize > 0 {
		base.CacheSize = override.CacheSize
	}

	base.AI = mergeAI(base.AI, override.AI)
	base.Serve = mergeServe(base.Serve, override.Serve)
	base.Crawler = mergeCrawler(base.Crawler, override.Crawler)

	return base
}

func mergeAI(base, override AIConfig) AIConfig {
	if override.BaseURL != "" {
		base.BaseURL = override.BaseURL
	}
	if override.Model != "" {
		base.Model = override.Model
	}
	if override.APIKey != "" {
		base.APIKey = override.APIKey
	}
	if override.MaxRetries > 0 {
		base.MaxRetries = override.MaxRetries
	}
	if override.BatchSize > 0 {
		base.BatchSize = override.BatchSize
	}
	if override.Temperature != nil {
		base.Temperature = override.Temperature
	}
	if override.TopP != nil {
		base.TopP = override.TopP
	}
	if override.MaxTokens != nil {
		base.MaxTokens = override.MaxTokens
	}
	if override.PresencePenalty != nil {
		base.PresencePenalty = override.PresencePenalty
	}
	if override.FrequencyPenalty != nil {
		base.FrequencyPenalty = override.FrequencyPenalty
	}
	return base
}

func mergeServe(base, override ServeConfig) ServeConfig {
	if override.Host != "" {
		base.Host = override.Host
	}
	if override.Port > 0 {
		base.Port = override.Port
	}
	if override.ReadTimeout > 0 {
		base.ReadTimeout = override.ReadTimeout
	}
	if override.ReadHeaderTimeout > 0 {
		base.ReadHeaderTimeout = override.ReadHeaderTimeout
	}
	if override.WriteTimeout > 0 {
		base.WriteTimeout = override.WriteTimeout
	}
	if override.IdleTimeout > 0 {
		base.IdleTimeout = override.IdleTimeout
	}
	return base
}

func mergeCrawler(base, override CrawlerConfig) CrawlerConfig {
	if override.Concurrency > 0 {
		base.Concurrency = override.Concurrency
	}
	if override.DelayMs > 0 {
		base.DelayMs = override.DelayMs
	}
	if override.TimeoutSec > 0 {
		base.TimeoutSec = override.TimeoutSec
	}
	if override.UserAgent != "" {
		base.UserAgent = override.UserAgent
	}
	return base
}

func applyEnvOverrides(cfg *Config) *Config {
	if v := os.Getenv("DATA_DIR"); v != "" {
		cfg.DataDir = v
	}
	if v := os.Getenv("AI_BASE_URL"); v != "" {
		cfg.AI.BaseURL = v
	}
	if v := os.Getenv("AI_MODEL"); v != "" {
		cfg.AI.Model = v
	}
	if v := os.Getenv("AI_API_KEY"); v != "" {
		cfg.AI.APIKey = v
	}
	if v := os.Getenv("SERVE_HOST"); v != "" {
		cfg.Serve.Host = v
	}
	if v := os.Getenv("SERVE_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Serve.Port = p
		}
	}
	if v := os.Getenv("SERVE_READ_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Serve.ReadTimeout = d
		}
	}
	if v := os.Getenv("SERVE_READ_HEADER_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Serve.ReadHeaderTimeout = d
		}
	}
	if v := os.Getenv("SERVE_WRITE_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Serve.WriteTimeout = d
		}
	}
	if v := os.Getenv("SERVE_IDLE_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Serve.IdleTimeout = d
		}
	}
	if v := os.Getenv("CRAWLER_CONCURRENCY"); v != "" {
		if c, err := strconv.Atoi(v); err == nil {
			cfg.Crawler.Concurrency = c
		}
	}
	if v := os.Getenv("CRAWLER_DELAY_MS"); v != "" {
		if d, err := strconv.Atoi(v); err == nil {
			cfg.Crawler.DelayMs = d
		}
	}
	return cfg
}
