// Full Go port of ../legacy/app.js. Every route runs in Go; verified with
// go-anything verify (14/14 fixtures). LEGACY_URL is unused once all routes are ported.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

type todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Done      bool   `json:"done"`
	CreatedAt string `json:"created_at"`
}

type store struct {
	mu    sync.RWMutex
	todos []todo
	next  int
}

func now() string { return time.Now().UTC().Format("2006-01-02T15:04:05.000Z") } // JS toISOString

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func uuid4() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	h := hex.EncodeToString(b)
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func main() {
	s := &store{todos: []todo{{1, "buy milk", false, now()}, {2, "ship go-anything", true, now()}}, next: 3}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte("<h1>Todos</h1>"))
	})
	mux.HandleFunc("GET /api/todos", func(w http.ResponseWriter, r *http.Request) {
		s.mu.RLock()
		list := make([]todo, 0, len(s.todos))
		done, filter := r.URL.Query()["done"]
		for _, t := range s.todos {
			if !filter || strconv.FormatBool(t.Done) == done[0] {
				list = append(list, t)
			}
		}
		s.mu.RUnlock()
		writeJSON(w, 200, map[string]any{"count": len(list), "items": list, "request_id": uuid4()})
	})
	mux.HandleFunc("GET /api/todos/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		s.mu.RLock()
		defer s.mu.RUnlock()
		for _, t := range s.todos {
			if err == nil && t.ID == id {
				writeJSON(w, 200, t)
				return
			}
		}
		writeJSON(w, 404, map[string]string{"error": "not found"})
	})
	mux.HandleFunc("POST /api/todos", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Title string }
		json.NewDecoder(http.MaxBytesReader(w, r.Body, 100<<10)).Decode(&in) // express.json limit
		if in.Title == "" {
			writeJSON(w, 422, map[string]string{"error": "title required"})
			return
		}
		s.mu.Lock()
		t := todo{s.next, in.Title, false, now()}
		s.next++
		s.todos = append(s.todos, t)
		s.mu.Unlock()
		w.Header().Set("Location", "/api/todos/"+strconv.Itoa(t.ID))
		writeJSON(w, 201, t)
	})
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		if r.PostFormValue("password") != "hunter2" {
			writeJSON(w, 401, map[string]string{"error": "bad credentials"})
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "sid", Value: randHex(8), Path: "/", HttpOnly: true})
		writeJSON(w, 200, map[string]string{"user": r.PostFormValue("user"), "access_token": randHex(16)})
	})
	mux.HandleFunc("GET /me", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test" {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(401)
			w.Write([]byte("Unauthorized"))
			return
		}
		writeJSON(w, 200, map[string]string{"user": "bob"})
	})
	mux.HandleFunc("GET /old-todos", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "/api/todos")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(301)
		w.Write([]byte("Moved Permanently. Redirecting to /api/todos"))
	})
	mux.HandleFunc("GET /logo.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write([]byte{0x89, 0x50, 0x4e, 0x47, 0, 0xff, 0xfe})
	})
	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"big": json.Number("9007199254740992"), "ratio": 0.5})
	})

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
