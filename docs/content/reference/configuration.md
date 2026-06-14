---
title: "Configuration"
description: "Environment variables, defaults, and the data directory."
weight: 20
---

fruityvice needs almost no configuration: it runs anonymously against public
data out of the box. The settings below let you tune politeness and storage.

## Defaults

| Setting | Default | Flag |
|---|---|---|
| Request pacing | 100ms between requests | `--rate` |
| Retries | 3 on 429/5xx | `--retries` |
| Per-request timeout | 15s | `--timeout` |
| On-disk cache | under the data directory | `--no-cache` to bypass |

## The data directory

Caches and any record store live under one data directory, chosen in this order:

1. `--data-dir`
2. `FRUITYVICE_DATA_DIR`
3. `$XDG_DATA_HOME/fruityvice`
4. `~/.local/share/fruityvice`

## Environment variables

Every flag has an environment fallback, prefixed `FRUITYVICE_` in
upper case with dashes as underscores. For example:

```bash
export FRUITYVICE_RATE=500ms       # same as --rate 500ms
export FRUITYVICE_DATA_DIR=~/data/fruityvice
```

Flags win over environment variables, which win over the built-in defaults.

## Sending records to a store

`--db` tees every emitted record into a store as a side effect of reading, so a
session fills a local database without a separate import step:

```bash
fruityvice all --db fruits.db         # SQLite file
fruityvice all --db 'postgres://...'
```
