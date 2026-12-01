package pipeline

import (
	"context"

	"github.com/nameeta35/notion-github-sync/internal/content"
)

// Source retrieves documents without deciding which content types are relevant.
type Source interface {
	Fetch(ctx context.Context, rootID string) ([]content.Document, error)
}

// Profile applies content-specific inclusion rules and determines output paths.
type Profile interface {
	Name() string
	Include(content.Document) bool
	OutputPath(content.Document) string
}

// Renderer converts a normalized document into a publishable representation.
type Renderer interface {
	Render(content.Document) ([]byte, error)
}

// Publisher writes rendered artifacts to a destination.
type Publisher interface {
	Publish(ctx context.Context, path string, body []byte) error
}
