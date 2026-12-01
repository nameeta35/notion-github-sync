package notion

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	apiBase         = "https://api.notion.com/v1"
	notionVersion   = "2022-06-28"
	maxRequestTries = 3
)

type Client struct {
	token      string
	httpClient *http.Client
	baseURL    string
}

func NewClient(token string) *Client {
	return newClient(token, &http.Client{Timeout: 20 * time.Second}, apiBase)
}

// newClient keeps transport and API URL injectable for deterministic HTTP tests.
func newClient(token string, httpClient *http.Client, baseURL string) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{token: token, httpClient: httpClient, baseURL: strings.TrimRight(baseURL, "/")}
}

type Page struct {
	ID     string  `json:"id"`
	Blocks []Block `json:"blocks"`
}

// Block retains the Notion block-specific payload as JSON so ingestion does not
// make assumptions about which content profile will interpret it.
type Block struct {
	ID          string          `json:"id"`
	Type        string          `json:"type"`
	HasChildren bool            `json:"has_children"`
	Data        json.RawMessage `json:"data,omitempty"`
	Children    []Block         `json:"children,omitempty"`
}

func (b *Block) UnmarshalJSON(data []byte) error {
	var envelope struct {
		ID          string `json:"id"`
		Type        string `json:"type"`
		HasChildren bool   `json:"has_children"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return err
	}
	b.ID, b.Type, b.HasChildren = envelope.ID, envelope.Type, envelope.HasChildren

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if payload, ok := fields[b.Type]; ok {
		b.Data = payload
	}
	return nil
}

type BlockChildren struct {
	Results    []Block `json:"results"`
	HasMore    bool    `json:"has_more"`
	NextCursor string  `json:"next_cursor"`
}

// GetBlockChildren retrieves all immediate children, following Notion cursors.
func (c *Client) GetBlockChildren(ctx context.Context, blockID string) (BlockChildren, error) {
	var all BlockChildren
	cursor := ""
	seenCursors := make(map[string]struct{})

	for {
		endpoint := fmt.Sprintf("%s/blocks/%s/children?page_size=100", c.baseURL, url.PathEscape(blockID))
		if cursor != "" {
			endpoint += "&start_cursor=" + url.QueryEscape(cursor)
		}
		body, err := c.get(ctx, endpoint)
		if err != nil {
			return all, fmt.Errorf("get children for block %s: %w", blockID, err)
		}

		var page BlockChildren
		if err := json.Unmarshal(body, &page); err != nil {
			return all, fmt.Errorf("decode children for block %s: %w", blockID, err)
		}
		all.Results = append(all.Results, page.Results...)
		if !page.HasMore {
			break
		}
		if page.NextCursor == "" {
			return all, fmt.Errorf("Notion returned has_more=true without next_cursor for block %s", blockID)
		}
		if _, exists := seenCursors[page.NextCursor]; exists {
			return all, fmt.Errorf("Notion repeated pagination cursor %q for block %s", page.NextCursor, blockID)
		}
		seenCursors[page.NextCursor] = struct{}{}
		cursor = page.NextCursor
	}
	return all, nil
}

// GetPageTree recursively retrieves all nested blocks and child pages beneath
// pageID. A child_page block's ID is also the ID used to fetch its page content.
func (c *Client) GetPageTree(ctx context.Context, pageID string) (Page, error) {
	if strings.TrimSpace(pageID) == "" {
		return Page{}, fmt.Errorf("page ID must not be empty")
	}
	page := Page{ID: pageID}
	visited := make(map[string]struct{})
	if err := c.populateChildren(ctx, pageID, &page.Blocks, visited); err != nil {
		return Page{}, err
	}
	return page, nil
}

func (c *Client) populateChildren(ctx context.Context, parentID string, destination *[]Block, visited map[string]struct{}) error {
	if _, exists := visited[parentID]; exists {
		return fmt.Errorf("repeated block or page ID %q while traversing Notion content", parentID)
	}
	visited[parentID] = struct{}{}

	children, err := c.GetBlockChildren(ctx, parentID)
	if err != nil {
		return err
	}
	*destination = children.Results

	for i := range *destination {
		block := &(*destination)[i]
		if block.HasChildren || block.Type == "child_page" {
			if err := c.populateChildren(ctx, block.ID, &block.Children, visited); err != nil {
				return fmt.Errorf("traverse %s block %s: %w", block.Type, block.ID, err)
			}
		}
	}
	return nil
}

func (c *Client) get(ctx context.Context, endpoint string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt < maxRequestTries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Notion-Version", notionVersion)
		req.Header.Set("Accept", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("request Notion API: %w", err)
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		if readErr != nil {
			return nil, fmt.Errorf("read Notion response: %w", readErr)
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return body, nil
		}

		lastErr = fmt.Errorf("Notion API returned %s: %s", resp.Status, strings.TrimSpace(string(body)))
		retryable := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
		if !retryable || attempt == maxRequestTries-1 {
			break
		}
		timer := time.NewTimer(retryDelay(resp.Header.Get("Retry-After"), attempt))
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
	return nil, lastErr
}

func retryDelay(retryAfter string, attempt int) time.Duration {
	if seconds, err := strconv.Atoi(retryAfter); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second
	}
	return time.Duration(200*(1<<attempt)) * time.Millisecond
}
