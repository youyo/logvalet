# logvalet

[日本語](README.ja.md) · [CLI reference](docs/cli.md)

Turn [Backlog](https://backlog.com/) issues, comments and activity into compact JSON for scripts and coding agents.

Logvalet is CLI-only. The former `mcp` and `mcp-stdio` commands have been removed. For remote MCP, see [Logbutler](https://github.com/youyo/logbutler), a separate service with its own authentication.

## Installation

Choose Homebrew or Go:

```bash
brew install youyo/tap/logvalet
# or
go install github.com/youyo/logvalet/cmd/logvalet@latest
```

## Quick start

Run `logvalet configure` interactively. Enter the profile name `work`, your space, base URL and API key. An existing default is not changed, so select the profile explicitly. Replace `OPS` and `OPS-123` with your project and issue keys.

```bash
logvalet configure
export LOGVALET_PROFILE=work
logvalet user me
logvalet issue context OPS-123
logvalet issue list -k OPS --assignee me --status not-closed
logvalet digest unified --project OPS --user me --since this-week
```

Preview a write with `--dry-run`. Confirm the profile and payload before removing the flag.

```bash
logvalet issue create --project-key OPS --summary "Fix login" --dry-run
```

## Poll for issue changes

Requires Bash and `jq`. Run this once per Backlog origin, account and project. `--init` starts at the latest activity and returns no history. Use a different checkpoint file for each combination.

```bash
set -eo pipefail
export LOGVALET_PROFILE=work
checkpoint=work-OPS.cursor
cursor=$(logvalet activity changes --project OPS --init --format json | jq -er '.next_cursor')
(set -C; printf '%s\n' "$cursor" > "$checkpoint")
```

For each poll, resume from the file in the same directory. Replace the first `jq` command in the loop with your processing step. Save progress only after success, even on empty pages.

```bash
set -eo pipefail
export LOGVALET_PROFILE=work
checkpoint=work-OPS.cursor
cursor=$(cat "$checkpoint")
while true; do
  page=$(logvalet activity changes --project OPS --cursor "$cursor" --format json)
  jq -c '.changes[]' <<< "$page"
  cursor=$(jq -er '.next_cursor' <<< "$page")
  printf '%s\n' "$cursor" > "$checkpoint.tmp"
  mv "$checkpoint.tmp" "$checkpoint"
  [[ $(jq -r '.has_more' <<< "$page") == true ]] || break
done
```

`--limit` counts activities, not issues (1–98, default 98). Only direct issue events (types 1–4) are grouped per page. Other events, including bulk edits, advance the cursor. Deduplicate retries by `activity_ids`. This is not an audit log.

## Further reading

- [Commands, filters, output formats and Claude Code skills](docs/cli.md)
- [Project conventions (Japanese)](docs/conventions-guide.md)

```bash
logvalet --help
logvalet activity changes --help
```

## License

MIT
