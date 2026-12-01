package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/nameeta35/notion-github-sync/internal/config"
	"github.com/nameeta35/notion-github-sync/internal/notion"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	client := notion.NewClient(cfg.NotionToken)
	page, err := client.GetPageTree(ctx, cfg.NotionRootPageID)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Connected to Notion. Retrieved page tree %s with %d top-level blocks.\n", page.ID, len(page.Blocks))
	fmt.Printf("Selected content profile: %s (ingestion milestone)\n", cfg.ContentProfile)
	fmt.Printf("Dry run: %t\n", cfg.DryRun)
}
