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

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	client := notion.NewClient(cfg.NotionToken)
	page, err := client.GetBlockChildren(ctx, cfg.NotionRootPageID)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Connected to Notion. Retrieved %d top-level blocks.\n", len(page.Results))
	fmt.Printf("Selected content profile: %s (preview-only milestone)\n", cfg.ContentProfile)
	fmt.Printf("Dry run: %t\n", cfg.DryRun)
	fmt.Println("Next: recursively normalize child pages and render selected content.")
}
