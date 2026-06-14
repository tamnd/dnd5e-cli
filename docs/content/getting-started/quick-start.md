---
title: "Quick start"
description: "Fetch your first record with dnd5e."
weight: 30
---

Once `dnd5e` is on your `PATH`, fetch a page. The argument is the path
of the page on dnd5e.com (everything after the host), or a full URL:

```bash
dnd5e page <path>
```

By default you get an aligned table. Ask for JSON when you want to pipe it:

```bash
$ dnd5e page <path> -o json
[
  {
    "id": "<path>",
    "url": "https://dnd5e.com/<path>",
    "title": "<path>",
    "body": "..."
  }
]
```

## Shape the output

The same flags work on every command:

```bash
dnd5e page <path> --fields id,url        # keep only these columns
dnd5e page <path> --template '{{.Body}}' # just the body text
dnd5e page <path> -o jsonl | jq .url     # one object per line, into jq
```

`-o` takes `table`, `json`, `jsonl`, `csv`, `tsv`, `url`, or `raw`. Left to
`auto`, it prints a table to a terminal and JSONL into a pipe, so the same
command reads well by hand and parses cleanly downstream. See
[output formats](/reference/output/) for the full contract.

## Follow the links

`links` lists the pages a page links to, and each one is a path you can fetch in
turn:

```bash
dnd5e links <path> -n 10                 # the first ten links
dnd5e links <path> -o url                # just the URLs
dnd5e links <path> -o url | head -3 | xargs -n1 dnd5e page
```

## Serve it instead

The same operations are available over HTTP and to agents over MCP:

```bash
dnd5e serve --addr :7777 &
curl -s 'localhost:7777/v1/page/<path>'          # NDJSON, one record per line
dnd5e mcp                                # MCP over stdio: page, links
```

## What to build next

This scaffold ships one example type, `page`, wired end to end so the whole
chain works today. To make it really about dnd5e, model the records you
care about in `dnd5e/` and declare their operations in
`dnd5e/domain.go`. Each one you add shows up as a command here, a route
under `serve`, and a tool under `mcp`, with no extra wiring. The
[guides](/guides/) cover the common jobs.
