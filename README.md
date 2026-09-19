# rescache-cli

Tiny HTTP JSON response cache. Stores entries by request hash and evicts them after a TTL.

## Quick start

```sh
go install github.com/vktoyota/rescache-cli@latest
echo '{"status":"ok"}' | rescache --dir cache --ttl 10m --key dns/a --op set
rescache --dir cache --ttl 10m --key dns/a --op get
```

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--dir` | `cache` | Directory for entry files. |
| `--ttl` | `10m` | Time to live for new entries. |
| `--key` | empty | Request hash key. Required for get, set, and delete. |
| `--op` | `get` | One of `get`, `set`, `delete`, `prune`. |

## Operations

- `set` reads JSON from stdin and writes an entry.
- `get` prints the cached body and exits 1 on a miss.
- `delete` removes one key.
- `prune` removes expired entries and prints a count.

## Sample input and output

```sh
$ echo '{"record":"dns-a"}' | rescache --dir cache --ttl 30s --key dns/a --op set
stored dns/a expires 2025-01-01T00:00:30Z

$ rescache --dir cache --ttl 30s --key dns/a --op get
{"record":"dns-a"}

$ rescache --dir cache --ttl 30s --op prune
removed 0 entries
```

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Success. |
| `1` | Cache miss or runtime error. |
| `2` | Bad flags or usage error. |

## Tests

```sh
go test ./...
```

Cache files are JSON documents named by the SHA-256 hash of the key. The body is stored as `json.RawMessage`, so malformed JSON is rejected before write.
