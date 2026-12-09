# Go Reverse Proxy with In-Memory Cache

A lightweight HTTP reverse proxy built with **Go** and its standard library. It forwards incoming HTTP requests to a configured upstream server and caches eligible responses in memory to reduce repeated requests and improve response times.

## Features

- HTTP reverse proxy using `net/http/httputil`.
- In-memory response caching.
- Configurable cache expiration (TTL).
- Maximum cache size of 100 MB with automatic eviction of older entries.
- Thread-safe cache operations using `sync.RWMutex`.
- SHA-256-based cache keys using the request method, URL, and selected headers.
- Periodic cleanup of expired cache entries.
- Cache status headers:
  - `X-Cache: HIT` — response served from cache.
  - `X-Cache: MISS` — response fetched from the upstream server.
  - `X-Cache-Age` — age of the cached response.

## Tech Stack

- **Go 1.22+**
- `net/http`
- `net/http/httputil`
- `sync`
- `crypto/sha256`

No external Go dependencies are required.

## Getting Started

### 1. Clone the repository

```bash
git clone <your-repository-url>
cd proxyServer
```

### 2. Initialize the Go module

If the project does not already contain a `go.mod` file:

```bash
go mod init proxyServer
```

### 3. Run the proxy

```bash
go run . -target https://httpbin.org
```

The proxy starts on port `8080` by default.

## Configuration

The application supports the following command-line flags:

| Flag | Default | Description |
|---|---|---|
| `-port` | `8080` | Port on which the proxy listens |
| `-target` | `http://example.com` | Upstream server URL |
| `-cache-ttl` | `5m` | Cache expiration duration |

The maximum cache size is currently configured to **100 MB** in `main.go`.

### Examples

Run on a custom port:

```bash
go run . -port 9090 -target https://httpbin.org
```

Set cache expiration to one minute:

```bash
go run . -target https://httpbin.org -cache-ttl 1m
```

Run with all options:

```bash
go run . -port 8080 -target https://httpbin.org -cache-ttl 30s
```

## Testing

With the proxy running, open another terminal.

### Test a cache miss

```bash
curl -i http://localhost:8080/get
```

Expected header:

```http
X-Cache: MISS
```

### Test a cache hit

Run the same request again:

```bash
curl -i http://localhost:8080/get
```

Expected headers:

```http
X-Cache: HIT
X-Cache-Age: 10s
```

The cache age will vary depending on when the response was stored.

### Test different endpoints

```bash
curl -i http://localhost:8080/get
curl -i http://localhost:8080/uuid
curl -i http://localhost:8080/ip
```

### Test query parameters

```bash
curl -i "http://localhost:8080/get?name=alice"
curl -i "http://localhost:8080/get?name=bob"
```

Different query parameters generate different cache keys.

### Test cache expiration

Start the proxy with a short TTL:

```bash
go run . -target https://httpbin.org -cache-ttl 10s
```

1. Send a request — expect `MISS`.
2. Repeat immediately — expect `HIT`.
3. Wait more than 10 seconds.
4. Send the request again — expect `MISS`.

## How It Works

### Cache Key Generation

Each cache key is generated using SHA-256 based on:

- HTTP request method.
- Request URL.
- `Accept-Encoding` header.
- `Accept-Language` header.

This allows different requests to have separate cache entries.

### Cache Expiration

Each cache entry stores an expiration timestamp. Expired entries are treated as cache misses and periodically removed by a background cleanup routine.

### Cache Eviction

The cache has a maximum configured size of 100 MB. When inserting a response would exceed this limit, older entries are removed to free up space.

### Concurrency

A `sync.RWMutex` protects the cache map:

- `RLock()` allows multiple concurrent read operations.
- `Lock()` ensures exclusive access during writes and cleanup.

## Learning Objectives

This project explores practical Go concepts, including:

- HTTP servers and reverse proxies.
- HTTP request and response handling.
- In-memory caching and cache key generation.
- Mutexes and concurrent access.
- Time-based cache expiration.
- Cache eviction strategies.
- Command-line configuration using `flag`.

## License

This project is licensed under the MIT License.