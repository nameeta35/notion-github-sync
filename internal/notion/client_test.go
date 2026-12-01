package notion

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

func testClient(server *httptest.Server) *Client {
	return newClient("test-token", server.Client(), server.URL)
}

func TestGetPageTreeTraversesNestedBlocksAndPaginates(t *testing.T) {
	var rootPageCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected authorization header: %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("Notion-Version") != notionVersion {
			t.Errorf("unexpected Notion-Version: %q", r.Header.Get("Notion-Version"))
		}

		switch {
		case r.URL.Path == "/v1/blocks/root/children":
			if r.URL.Query().Get("page_size") != "100" {
				t.Errorf("expected page_size=100, got %q", r.URL.Query().Get("page_size"))
			}
			if r.URL.Query().Get("start_cursor") == "" {
				rootPageCalls.Add(1)
				fmt.Fprint(w, `{"results":[{"id":"paragraph-1","type":"paragraph","has_children":false,"paragraph":{"rich_text":[]}},{"id":"child-page","type":"child_page","has_children":false,"child_page":{"title":"Backtracking"}}],"has_more":true,"next_cursor":"cursor-2"}`)
				return
			}
			if got := r.URL.Query().Get("start_cursor"); got != "cursor-2" {
				t.Errorf("unexpected cursor: %q", got)
			}
			rootPageCalls.Add(1)
			fmt.Fprint(w, `{"results":[{"id":"heading-1","type":"heading_2","has_children":false,"heading_2":{"rich_text":[]}}],"has_more":false,"next_cursor":null}`)
		case r.URL.Path == "/v1/blocks/child-page/children":
			fmt.Fprint(w, `{"results":[{"id":"nested-list","type":"bulleted_list_item","has_children":true,"bulleted_list_item":{"rich_text":[]}}],"has_more":false,"next_cursor":null}`)
		case r.URL.Path == "/v1/blocks/nested-list/children":
			fmt.Fprint(w, `{"results":[{"id":"nested-paragraph","type":"paragraph","has_children":false,"paragraph":{"rich_text":[]}}],"has_more":false,"next_cursor":null}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	page, err := testClient(server).GetPageTree(context.Background(), "root")
	if err != nil {
		t.Fatalf("GetPageTree returned error: %v", err)
	}
	if page.ID != "root" {
		t.Fatalf("page ID = %q, want root", page.ID)
	}
	if got := rootPageCalls.Load(); got != 2 {
		t.Fatalf("root pagination calls = %d, want 2", got)
	}
	if len(page.Blocks) != 3 {
		t.Fatalf("root block count = %d, want 3", len(page.Blocks))
	}
	childPage := page.Blocks[1]
	if childPage.Type != "child_page" || len(childPage.Children) != 1 {
		t.Fatalf("child page was not traversed: %#v", childPage)
	}
	nested := childPage.Children[0]
	if len(nested.Children) != 1 || nested.Children[0].ID != "nested-paragraph" {
		t.Fatalf("nested block was not traversed: %#v", nested)
	}
	if string(childPage.Data) != `{"title":"Backtracking"}` {
		t.Fatalf("raw block payload was not retained: %s", childPage.Data)
	}
}

func TestGetBlockChildrenRejectsRepeatedCursor(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"results":[],"has_more":true,"next_cursor":"same-cursor"}`)
	}))
	defer server.Close()

	_, err := testClient(server).GetBlockChildren(context.Background(), "root")
	if err == nil || !strings.Contains(err.Error(), "repeated pagination cursor") {
		t.Fatalf("expected repeated cursor error, got %v", err)
	}
}

func TestGetPageTreeRejectsEmptyPageID(t *testing.T) {
	client := NewClient("token")
	if _, err := client.GetPageTree(context.Background(), " "); err == nil {
		t.Fatal("expected empty page ID error")
	}
}

func TestGetRetriesTransientServerError(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			http.Error(w, "temporary failure", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, `{"results":[],"has_more":false,"next_cursor":null}`)
	}))
	defer server.Close()

	_, err := testClient(server).GetBlockChildren(context.Background(), "root")
	if err != nil {
		t.Fatalf("expected retry to succeed, got %v", err)
	}
	if got := calls.Load(); got != 2 {
		t.Fatalf("request count = %d, want 2", got)
	}
}

func TestGetBlockChildrenEscapesBlockID(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		fmt.Fprint(w, `{"results":[],"has_more":false,"next_cursor":null}`)
	}))
	defer server.Close()

	blockID := "id with/slash"
	_, err := testClient(server).GetBlockChildren(context.Background(), blockID)
	if err != nil {
		t.Fatalf("GetBlockChildren returned error: %v", err)
	}
	want := "/v1/blocks/" + url.PathEscape(blockID) + "/children"
	if gotPath != want {
		t.Fatalf("request path = %q, want %q", gotPath, want)
	}
}
