// Front door: routes registered in routes.go run in Go; every other request is
// proxied to the legacy app (Strangler Fig).
package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"time"
)

func main() {
	legacy, err := url.Parse(getenv("LEGACY_URL", "http://127.0.0.1:8300"))
	if err != nil {
		log.Fatalf("LEGACY_URL: %v", err)
	}
	mux := http.NewServeMux()
	registerRoutes(mux)
	proxy := httputil.NewSingleHostReverseProxy(legacy)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { // not ported yet
		// Without this, Go adds a sniffed Content-Type when the legacy app sends none.
		w.Header()["Content-Type"] = nil
		proxy.ServeHTTP(w, r)
	})

	addr := getenv("ADDR", ":8080")
	log.Printf("listening on %s, legacy app at %s", addr, legacy)
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
