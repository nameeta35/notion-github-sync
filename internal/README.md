# Internal packages

- `config`: environment-based runtime configuration.
- `content`: normalized source-neutral document model.
- `notion`: Notion API transport and pagination.
- `pipeline`: interfaces that keep source, content profile, renderer, and publisher replaceable.

Add content-specific rules under `internal/profiles/<profile-name>`. Avoid DSA-specific assumptions in the Notion client or shared document model.
