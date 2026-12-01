# notion-github-sync

A Go-based publishing pipeline that turns selected Notion content into version-controlled Markdown. It starts with DSA coding patterns, but the design is intentionally content-type agnostic so it can later publish engineering articles, tutorials, architecture notes, and other curated collections.

## Design

```
Notion source -> recursive block reader -> content-type selector
             -> content-specific renderer -> publisher -> GitHub
```

- **Source adapter** fetches Notion pages and nested blocks.
- **Content profile** decides which documents belong in a collection and defines output paths.
- **Renderer** converts normalized content into Markdown.
- **Publisher** writes generated files to a destination repository.
- **Pipeline** coordinates these pieces without depending on one article type or destination.

The first profile is `dsa-pattern`. Future profiles can include `engineering-article`, `system-design`, and `tutorial` without rewriting the Notion client or pipeline.

## Milestones

1. Read a Notion page and recursively retrieve nested blocks, including pagination.
2. Normalize Notion blocks into a source-neutral document model.
3. Add the DSA-pattern profile and Markdown renderer.
4. Preview generated files locally before publishing.
5. Publish only changed files to GitHub.
6. Add more content profiles and incremental/scheduled sync.

## Configuration

Copy `.env.example` to `.env` and set credentials. Never commit real tokens.

- `NOTION_TOKEN`: Notion internal integration token. Share the source page with the integration.
- `NOTION_ROOT_PAGE_ID`: root page to scan.
- `GITHUB_TOKEN`: fine-grained token with Contents read/write access to the destination repository.
- `GITHUB_OWNER`, `GITHUB_REPO`, `GITHUB_BRANCH`: publishing destination (initially the DSA repository).

## Run

Requires Go 1.22+.

```bash
go run ./cmd/sync
```

The first milestone is read/inspect/preview. Remote publishing remains disabled until the generated Markdown has been reviewed.

## Scope and safety

- Notion is read-only; this tool does not modify source pages.
- Generated content is written locally before remote publishing.
- Content-specific inclusion rules live in profiles, not in the Notion client. This keeps unrelated notes (such as schedules and interview reminders) out of article exports.
- Credentials come from environment variables and must never be committed.
