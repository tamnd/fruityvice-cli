---
title: "CLI"
description: "Every command and subcommand, with the flags that matter."
weight: 10
---

```
fruityvice <command> [arguments] [flags]
```

Run `fruityvice <command> --help` for the full flag list on any command.

## Commands

| Command | What it does |
|---|---|
| `all` | List all fruits (49 records) |
| `fruit <name>` | Get a single fruit by name |
| `family <family>` | List fruits by plant family (e.g. Rosaceae) |
| `genus <genus>` | List fruits by plant genus (e.g. Malus) |
| `order <order>` | List fruits by plant order (e.g. Rosales) |
| `serve [--addr]` | Serve the operations over HTTP as NDJSON |
| `mcp` | Run as an MCP server over stdio |
| `version` | Print the version and exit |

## Record fields

Every command emits `Fruit` records with these fields:

| Field | Type | Description |
|---|---|---|
| `id` | int | Numeric fruit ID |
| `name` | string | Common name (e.g. Apple) |
| `family` | string | Plant family (e.g. Rosaceae) |
| `genus` | string | Plant genus (e.g. Malus) |
| `order` | string | Plant order (e.g. Rosales) |
| `calories` | float | Calories per 100g |
| `fat` | float | Fat (g per 100g) |
| `sugar` | float | Sugar (g per 100g) |
| `carbohydrates` | float | Carbohydrates (g per 100g) |
| `protein` | float | Protein (g per 100g) |

## Global flags

These are shared by every operation.

| Flag | Meaning |
|---|---|
| `-o, --output` | Output format: `auto`, `table`, `json`, `jsonl`, `csv`, `tsv`, `url`, `raw` |
| `--fields` | Comma-separated columns to keep |
| `--template` | Go text/template applied per record |
| `--no-header` | Omit the header row in `table` and `csv` |
| `-n, --limit` | Stop after N records (0 means no limit) |
| `--rate` | Minimum delay between requests |
| `--retries` | Retry attempts on rate limit or 5xx |
| `--timeout` | Per-request timeout |
| `--data-dir` | Override the data directory |
| `--no-cache` | Bypass on-disk caches |
| `--db` | Tee every record into a store (e.g. `out.db`, `postgres://...`) |
| `-v, --verbose` | Increase verbosity (repeatable) |
| `-q, --quiet` | Suppress progress output |
| `--color` | `auto`, `always`, or `never` |

See [output formats](/reference/output/) for what `-o`, `--fields`, and
`--template` produce, and [configuration](/reference/configuration/) for
environment variables and defaults.
