# Architecture and extension points

## Data flow

```
Configuration
    |
    v
Notion Source Adapter
    |  fetch pages, paginate blocks, traverse child pages
    v
Normalized Document Tree
    |
    +----> DSA Pattern Profile ------> DSA Markdown Renderer -------+
    |                                                              |
    +----> Engineering Article Profile -> Article Renderer --------+--> Publisher
    |                                                              |      |
    +----> System Design Profile ----> System Design Renderer -----+      v
                                                                     GitHub repo
```

## Package boundaries

### Source adapter: `internal/notion`

Responsible for HTTP, authentication, Notion API versioning, pagination, retries, and converting API responses into source-layer types. It must not decide whether a page is a coding pattern or an engineering article.

### Normalized content: `internal/content`

A source-neutral tree of documents and blocks. It should preserve semantic structure and metadata without exposing raw Notion response objects to profiles or renderers.

### Profiles: `internal/profiles/<name>`

A profile selects documents, validates required content, assigns output paths, and optionally extracts profile-specific metadata. Examples:

- `dsa-pattern`: coding patterns, problem-solving approach, Java code, complexity, variants.
- `engineering-article`: title, summary, context, incident/technical narrative, diagrams or image references, references.
- `system-design`: requirements, constraints, components, data flow, trade-offs, failure modes.
- `tutorial`: prerequisites, ordered steps, code samples, expected results.

Profiles should be independently testable with normalized document fixtures.

### Renderers: `internal/markdown` and profile-specific rendering

Shared Markdown primitives belong in the common renderer. Profile-specific templates should control ordering and presentation. Do not bake a DSA page layout into the generic Notion block converter.

### Publisher: `internal/github`

Responsible for destination repository paths, authentication, comparing remote content, and creating updates. It should accept rendered artifacts rather than Notion blocks.

### Orchestration: `internal/pipeline`

Coordinates source -> profile -> renderer -> publisher. The orchestration layer should depend on interfaces, allowing mock implementations in tests.

## Important design choice: one source, multiple profiles

The same Notion hierarchy may eventually contain several kinds of useful material. The pipeline should not assume one root page equals one output repository or one content type. A future configuration can define multiple named jobs, each with its own source root, profile, destination, and output prefix.

Avoid building a complex plugin registry now. Start with explicit profile registration in code; introduce configuration-driven registration only when a second real profile is implemented.

## File identity and idempotency

Use stable source page IDs as the identity key. Titles and slugs can change; they should not be the only way to identify an existing published page. Store source IDs in generated Markdown front matter or a small manifest so future syncs can update the correct file.

## Content safety

- Preview before publishing.
- Never log tokens or authorization headers.
- Do not overwrite hand-maintained files outside the configured generated-content directory.
- Do not automatically delete remote files when a source page disappears.
- Make filtering decisions observable so excluded pages can be audited.
