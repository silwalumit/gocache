# GoCache

An in-memory cache server with TCP interface written in Go.

## Installation

```bash
go install github.com/silwalumit/gocache/cmd/gocache@latest
```

Or build from source:

```bash
git clone https://github.com/silwalumit/gocache.git
cd gocache
go build -o gocache ./cmd/gocache
```

## Usage

```bash
# Start server with defaults (port 6969)
./gocache

# Custom port with logging
./gocache -port 8080 -v

# All flags
./gocache -port 8080 -cleanup 30s -v
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-port` | 6969 | Server port |
| `-cleanup` | 10s | Cleanup interval for expired keys |
| `-v` | false | Enable logging |

### Environment Variables

| Variable | Description |
|----------|-------------|
| `GOCACHE_PORT` | Server port |
| `GOCACHE_CLEANUP` | Cleanup interval |
| `GOCACHE_VERBOSE` | Enable logging |

## Commands

Connect to the server:

```bash
nc localhost 6969
```

### SET

Store a key-value pair (default TTL: 24 hours).

```
SET key value
```

### GET

Retrieve a value by key.

```
GET key
```

### DELETE

Remove a key.

```
DELETE key
```

## Example

```bash
$ nc localhost 6969
SET name john
OK
GET name
john
DELETE name
OK
GET name
ERR key not found: name
```

## Project Structure

```
gocache/
├── cmd/gocache/        # Binary entry point
├── client/             # Client library (coming soon)
└── internal/
    ├── cache/          # Core cache implementation
    ├── config/         # Configuration
    └── server/         # TCP server
```

