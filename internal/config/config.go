package config

import (
	"fmt"
	"os"
)

type Config struct {
	NotionToken      string
	NotionRootPageID string
	GitHubToken      string
	GitHubOwner      string
	GitHubRepo       string
	GitHubBranch     string
	ContentProfile   string
	OutputDir        string
	DryRun           bool
}

func Load() (Config, error) {
	cfg := Config{
		NotionToken:      os.Getenv("NOTION_TOKEN"),
		NotionRootPageID: os.Getenv("NOTION_ROOT_PAGE_ID"),
		GitHubToken:      os.Getenv("GITHUB_TOKEN"),
		GitHubOwner:      os.Getenv("GITHUB_OWNER"),
		GitHubRepo:       os.Getenv("GITHUB_REPO"),
		GitHubBranch:     envOr("GITHUB_BRANCH", "main"),
		ContentProfile:   envOr("CONTENT_PROFILE", "dsa-pattern"),
		OutputDir:        envOr("OUTPUT_DIR", "output"),
		DryRun:           envOr("DRY_RUN", "true") != "false",
	}
	if cfg.NotionToken == "" || cfg.NotionRootPageID == "" {
		return Config{}, fmt.Errorf("NOTION_TOKEN and NOTION_ROOT_PAGE_ID must be set")
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
