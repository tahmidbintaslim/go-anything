package main

import "net/http"

// registerRoutes wires the routes already ported to Go. Anything not registered
// here falls through to the legacy app. Include the method in the pattern so other
// methods on the same path still reach the legacy app:
//
//	mux.HandleFunc("GET /api/search", searchHandler)
func registerRoutes(mux *http.ServeMux) { registerNotes(mux) }
