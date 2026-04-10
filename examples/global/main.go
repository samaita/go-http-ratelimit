package main

import (
	"fmt"
	"net/http"
	"time"

	ratelimit "github.com/samaita/go-http-ratelimit"
)

func main() {
	rl := ratelimit.New(ratelimit.Config{
		Rate:   10,
		Window: time.Minute,
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello from global rate-limited handler")
	})

	fmt.Println("listening on :8080 — global: 10 req/min")
	http.ListenAndServe(":8080", rl.Middleware(mux))
}
