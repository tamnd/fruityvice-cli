---
title: "Quick start"
description: "Fetch your first record with fruityvice."
weight: 30
---

Once `fruityvice` is on your `PATH`, list all fruits or fetch one by name:

```bash
fruityvice all
fruityvice fruit apple
```

By default you get an aligned table. Ask for JSON when you want to pipe it:

```bash
$ fruityvice fruit apple -o json
[
  {
    "id": 6,
    "name": "Apple",
    "family": "Rosaceae",
    "genus": "Malus",
    "order": "Rosales",
    "calories": 52,
    "fat": 0.4,
    "sugar": 10.3,
    "carbohydrates": 11.4,
    "protein": 0.3
  }
]
```

## Filter by taxonomy

```bash
fruityvice family Rosaceae       # all fruits in the rose family
fruityvice genus Malus           # all fruits in genus Malus
fruityvice order Rosales         # all fruits in order Rosales
```

## Shape the output

The same flags work on every command:

```bash
fruityvice all --fields name,calories           # keep only these columns
fruityvice all --template '{{.Name}}: {{.Calories}} cal'
fruityvice all -o jsonl | jq '.name'            # one object per line, into jq
fruityvice all -o csv > fruits.csv              # spreadsheet-ready
```

`-o` takes `table`, `json`, `jsonl`, `csv`, `tsv`, `url`, or `raw`. Left to
`auto`, it prints a table to a terminal and JSONL into a pipe, so the same
command reads well by hand and parses cleanly downstream. See
[output formats](/reference/output/) for the full contract.

## Serve it instead

The same operations are available over HTTP and to agents over MCP:

```bash
fruityvice serve --addr :7777 &
curl -s 'localhost:7777/v1/all'      # NDJSON, one record per line
fruityvice mcp                       # MCP over stdio
```
