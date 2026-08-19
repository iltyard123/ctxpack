# ctxpack

Context Packer ranks retrieved snippets and fits the highest-scoring ones into a token budget.
It reads one JSON document per snippet, emits a text context block or JSON, and reports omitted items.

## Quick start

```sh
git clone https://github.com/iltyard123/ctxpack
cd ctxpack
go run . snippets/ --budget 2048
```

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--budget` | `2048` | Maximum estimated tokens in the context block. |
| `--format` | `text` | Output as `text` or `json`. |
| `--min-score` | `0` | Drop snippets with a lower score before packing. |
| `-h`, `--help` | | Print usage and exit. |

## Snippet files

Each `*.json` file in the directory describes one snippet:

```json
{
  "id": "retry-policy",
  "title": "Retry policy",
  "text": "Retry idempotent requests with exponential backoff.",
  "score": 0.87,
  "tags": ["network"]
}
```

`id` and `text` are required. `title` defaults to `id`. `score` defaults to `0`.

## Output

Text output is a Markdown block suitable for pasting into a prompt:

```text
# context budget 2048, used 54, omitted 1

## Retry policy (retry-policy)

Retry idempotent requests with exponential backoff.
```

JSON output includes the budget, estimated usage, selected snippets, and omitted count:

```sh
go run . snippets/ --budget 512 --format json
```

```json
{"budget":512,"used_tokens":54,"snippets":[{"id":"retry-policy"}],"omitted":1}
```

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Context block written. |
| `1` | Directory, JSON, or output error. |
| `2` | Invalid flags or arguments. |

## Tests

```sh
go test ./...
```

Token estimates are approximate: four characters count as one token plus a fixed per-snippet overhead.
