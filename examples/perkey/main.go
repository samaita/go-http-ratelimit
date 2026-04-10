package main

import (
	"fmt"
	"net/http"
	"time"

	ratelimit "github.com/samaita/go-http-ratelimit"
)

func main() {
	rl := ratelimit.New(ratelimit.Config{
		KeyFunc: func(r *http.Request) string {
			// Use the X-User-ID header as the rate limit key.
			return r.Header.Get("X-User-ID")
		},
		Rules: []ratelimit.Rule{
			{Key: "POST /api/order", Rate: 5, Window: time.Minute},
			{Key: "GET /api/product/:id", Rate: 100, Window: time.Minute},
			{Key: "* /api/admin/*", Rate: 20, Window: time.Minute},
		},
		DefaultRate:   50,
		DefaultWindow: time.Minute,
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/api/order", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "order endpoint")
	})
	mux.HandleFunc("/api/product/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "product endpoint")
	})
	mux.HandleFunc("/api/admin/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "admin endpoint")
	})

	fmt.Println("listening on :8081 — per-key rate limiting")
	http.ListenAndServe(":8081", rl.Middleware(mux))
}
