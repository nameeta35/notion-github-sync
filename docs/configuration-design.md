# Configuration design (proposal)

The current environment variables bootstrap a single job. When the second content profile is added, evolve this into named sync jobs rather than adding more profile-specific global variables.

Conceptual future configuration:

```yaml
notion:
  token_env: NOTION_TOKEN

jobs:
  - name: dsa-patterns
    source:
      root_page_id_env: NOTION_DSA_ROOT_PAGE_ID
    profile: dsa-pattern
    destination:
      provider: github
      owner: nameeta35
      repository: dsa-coding-patterns-and-variants
      branch: main
      path_prefix: generated/dsa

  - name: engineering-articles
    source:
      root_page_id_env: NOTION_ARTICLES_ROOT_PAGE_ID
    profile: engineering-article
    destination:
      provider: github
      owner: nameeta35
      repository: production-engineering-diaries
      branch: main
      path_prefix: articles
```

This is a design sketch, not implemented configuration. Secrets remain environment variables; never place token values in YAML or commit them. Keep the first implementation single-job and simple until a second profile is ready.
