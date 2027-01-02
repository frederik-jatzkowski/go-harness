# Running in CI

Add go-harness to `go.mod` as shown in the [quickstart](quickstart.md#set-up-the-module).
CI then uses the version your module pins.

## GitHub Actions

```yaml
name: Architecture

on:
  pull_request:
  push:
    branches: [main]

permissions:
  contents: read

jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - run: go tool go-harness check
```

The job fails on any finding. If your module uses custom build tags, add one check for
each combination, such as `go tool go-harness check --tags preview`.

With [your own plugins](plugins/custom.md), run the command of your tool module instead.

## Keep the generated skill current

If you commit a generated skill, add a step that regenerates it and fails when the
result differs. Use the same `--name` and `--use` values as in the committed skill.
`git add --intent-to-add` makes the comparison include new reference files.

```yaml
      - name: Check the generated skill
        run: |
          go tool go-harness skill generate \
            --name backend-architecture \
            --use "Use when changing Go backend declarations." \
            --output .agents/skills/backend-architecture
          git add --intent-to-add -- .agents/skills/backend-architecture
          git diff --exit-code -- .agents/skills/backend-architecture
```

The skill can change when you update go-harness. Regenerate it in the same commit.
