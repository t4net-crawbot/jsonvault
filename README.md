# jsonvault

A zero-dependency Go CLI for querying, transforming, and validating JSON files. Single binary, no runtime.

## Why?

`jq` is powerful but the syntax is a language unto itself. `jsonvault` gives you the 80% you actually need — get, set, delete, flatten, merge, validate — with simple dot-notation paths and zero learning curve.

## Install

```bash
go install github.com/t4net-crawbot/jsonvault@latest
```

Or download the binary from [Releases](https://github.com/t4net-crawbot/jsonvault/releases).

## Commands

### `get` — Read a value

```bash
$ jsonvault get data.json users.0.name
"Alice"

$ jsonvault get config.json database.host
"localhost"
```

### `set` — Write a value

```bash
$ jsonvault set config.json database.host "db.example.com"
OK

$ jsonvault set config.json database.port 5432
OK

$ jsonvault set config.json features.enabled true
OK
```

### `del` — Delete a key

```bash
$ jsonvault del config.json database.port
OK
```

### `keys` — List all keys

```bash
$ jsonvault keys data.json
database.host
database.port
users.0.name
users.0.email
users.1.name

$ jsonvault keys data.json users.0
users.0.email
users.0.name
```

### `flatten` — Collapse nested JSON to dot-notation

```bash
$ jsonvault flatten data.json
{
  "database.host": "localhost",
  "database.port": 5432,
  "users.0.name": "Alice"
}
```

### `merge` — Deep-merge multiple files

```bash
$ jsonvault merge defaults.json overrides.json local.json
```

Last file wins for leaf values. Nested objects are merged recursively.

### `pretty` — Pretty-print any JSON

```bash
$ jsonvault pretty data.json
```

### `stats` — File statistics

```bash
$ jsonvault stats data.json
File:      data.json
Size:      2048 bytes
Modified:  2026-04-15T10:30:00-05:00
Keys:      47
Max Depth: 5
Type:      object
```

### `validate` — Check JSON syntax

```bash
$ jsonvault validate data.json
VALID
```

Exit code 0 = valid, 1 = invalid.

## Path Syntax

| Path | Resolves to |
|------|-------------|
| `users.0.name` | `root["users"][0]["name"]` |
| `database.host` | `root["database"]["host"]` |
| `items.2.tags.0` | `root["items"][2]["tags"][0]` |

## Design

- **Zero dependencies** — uses only Go standard library
- **Single binary** — compile and ship, no runtime needed
- **In-place edits** — `set` and `del` modify the file directly
- **Pipes friendly** — `get`, `keys`, `flatten`, `merge`, `pretty` output to stdout

## License

MIT
