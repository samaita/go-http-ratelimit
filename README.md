# go-http-ratelimit

Lightweight, framework-agnostic HTTP rate limiting middleware for Go. Pure `net/http` — zero external dependencies.

## Install

```bash
go get github.com/samaita/go-http-ratelimit
```

## Usage

### Global Rate Limit

One rule for all incoming requests.

```go
rl := ratelimit.New(ratelimit.Config{
    Rate:   100,
    Window: time.Minute,
})

mux := http.NewServeMux()
mux.HandleFunc("/api/resource", handleResource)

http.ListenAndServe(":8080", rl.Middleware(mux))
```

### Per-Key Rate Limit

Different rate limits per user, method, and endpoint.

`KeyFunc` extracts the rate limit key from each request. The returned string is matched against `Rules` to determine which limit applies.

```go
rl := ratelimit.New(ratelimit.Config{
    KeyFunc: func(r *http.Request) string {
        return r.Header.Get("X-User-ID")
    },
    Rules: []ratelimit.Rule{
        {Key: "POST /api/order",            Rate: 10,  Window: time.Minute},
        {Key: "GET /api/product/:id",        Rate: 100, Window: time.Minute},
        {Key: "* /api/admin/*",              Rate: 5,   Window: time.Minute},
        {Key: "GET /api/user/:id/profile",   Rate: 50,  Window: time.Minute},
    },
    DefaultRate:   30,
    DefaultWindow: time.Minute,
})
```

#### Rule Key Patterns

| Pattern | Matches |
|---|---|
| `POST /api/order` | Exact method + path |
| `GET /api/product/:id` | Any product ID |
| `GET /api/user/:id/profile` | Mixed static + wildcard segments |
| `* /api/admin/*` | Any method, any path under `/api/admin/` |

Rules are matched per request. If no rule matches, `DefaultRate` and `DefaultWindow` apply.

Each unique `KeyFunc` output gets its own counter — so user A and user B are tracked independently.

### Custom Error Response

```go
rl := ratelimit.New(ratelimit.Config{
    Rate:   100,
    Window: time.Minute,
    ErrorHandler: func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusTooManyRequests)
        w.Write([]byte(`{"error":"rate limit exceeded","retry_after":60}`))
    },
})
```

### Redis Store (Distributed)

For multi-instance deployments, use the Redis store adapter.

```go
import (
    goredis "github.com/redis/go-redis/v9"
    ratelimitredis "github.com/samaita/go-http-ratelimit/redis"
)

client := goredis.NewClient(&goredis.Options{Addr: "localhost:6379"})
store := ratelimitredis.New(client)

rl := ratelimit.New(ratelimit.Config{
    Rate:   100,
    Window: time.Minute,
    Store:  store,
})
```

## Response Headers

Every response includes standard rate limit headers:

```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 42
X-RateLimit-Reset: 1718000000
```

## License
MIT