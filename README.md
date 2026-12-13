# vstore-cli

Store small float vectors in one JSON file and rank them with cosine similarity. The CLI is a single Go binary with no third-party packages.

## Quick start

```sh
go build -o vstore .
./vstore put doc-1 examples/doc-1.json
# stored doc-1 (4 dims)
./vstore query examples/query.json -k 2
# [{"vector":{"id":"doc-1","values":[0.9,0.1,0.2,0.0]},"score":0.976}]
```

Build from a checkout if you prefer the module path:

```sh
go install github.com/hefox856/vstore-cli@latest
```

## Commands

| Command | Purpose |
| --- | --- |
| `vstore put <id> <vec.json>` | Add or replace a vector. |
| `vstore get <id>` | Print one stored vector as JSON. |
| `vstore query <vec.json> [-k N]` | Rank stored vectors by cosine similarity. |
| `vstore list` | Print every id and dimension count. |
| `vstore delete <id>` | Remove a vector. |
| `vstore fetch <id> <url>` | Read one vector from an HTTP endpoint. |

The vector file can be a raw JSON array or an object with a `values` field:

```json
[0.9, 0.1, 0.2, 0.0]
```

## Store and flags

- `-store <path>` selects the JSON store. Default: `vectors.json`.
- `VSTORE_PATH` sets the same path when the flag is absent.
- `-k <n>` limits query results. Default: `5`.

The store is a JSON array of `{"id": "...", "values": [...]}` objects. Writes go through a temp file and rename, so an interrupted write does not leave a half-written store.

## HTTP fetch

`fetch` performs a GET request with a five second timeout and a 1 MiB response cap. The endpoint must return a vector object:

```json
{"id": "remote-doc", "values": [0.4, 0.8, 0.1]}
```

The id from the command line replaces the id in the response, so the same remote payload can be stored under different local names.

## How search works

Cosine similarity compares direction, not magnitude. Query skips vectors whose dimension count does not match the query vector. Zero-length vectors are rejected by the store and ignored during ranking. Results are sorted by score descending, then by id for stable output.

## Development

```sh
gofmt -w .
go vet ./...
go test ./...
```

Tests cover cosine edge cases, put/get/delete, ranking order, and the HTTP fetch client.

## Limits

This is a small local index. It loads the whole file for each command and is not suitable for large collections or concurrent writers. Use a real vector database when you need persistence, filtering, or scale.
