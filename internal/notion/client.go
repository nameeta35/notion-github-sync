package notion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const (
	apiBase       = "https://api.notion.com/v1"
	notionVersion = "2022-06-28"
)

type Client struct {
	token      string
	httpClient *http.Client
}

func NewClient(token string) *Client {
	return &Client{
		token:      token,
		httpClient: &http.Client{Timeout: 20 * time.Second},
	}
}

type BlockChildren struct {
	Results    []Block `json:"results"`
	HasMore    bool    `json:"has_more"`
	NextCursor string  `json:"next_cursor"`
}

type Block struct {
	ID          string          `json:"id"`
	Type        string          `json:"type"`
	HasChildren bool            `json:"has_children"`
	ChildPage   *ChildPageData  `json:"child_page,omitempty"`
	Paragraph   json.RawMessage `json:"paragraph,omitempty"`
	Heading1    json.RawMessage `json:"heading_1,omitempty"`
	Heading2    json.RawMessage `json:"heading_2,omitempty"`
	Heading3    json.RawMessage `json:"heading_3,omitempty"`
	BulletedListItem json.RawMessage `json:"bulleted_list_item,omitempty"`
	NumberedListItem json.RawMessage `json:"numbered_list_item,omitempty"`
	Code        json.RawMessage `json:"code,omitempty"`
	Quote       json.RawMessage `json:"quote,omitempty"`
	Callout     json.RawMessage `json:"callout,omitempty"`
}

type ChildPageData struct {
	Title string `json:"title"`
}

// GetBlockChildren reads every page of child blocks. Recursive traversal is
// deliberately handled by a higher-level source adapter.
func (c *Client) GetBlockChildren(ctx context.Context, blockID string) (BlockChildren, error) {
	var all BlockChildren
	cursor := ""
	for {
		endpoint := fmt.Sprintf("%s/blocks/%s/children?page_size=100", apiBase, url.PathEscape(blockID))
		if cursor != "" {
			endpoint += "&start_cursor=" + url.QueryEscape(cursor)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return all, err
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Notion-Version", notionVersion)
		req.Header.Set("Accept", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return all, fmt.Errorf("request Notion block children: %w", err)
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			resp.Body.Close()
			return all, fmt.Errorf("Notion API returned %s", resp.Status)
		}

		var page BlockChildren
		err = json.NewDecoder(resp.Body).Decode(&page)
		resp.Body.Close()
		if err != nil {
			return all, fmt.Errorf("decode Notion response: %w", err)
		}
		all.Results = append(all.Results, page.Results...)
		if !page.HasMore || page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	return all, nil
}
