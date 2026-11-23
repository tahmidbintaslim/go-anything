package main

// Go port of the Ruby (WEBrick) notes API in ../app/server.rb, verified with go-anything.

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"sync"
	"time"
)

type note struct {
	ID        int      `json:"id"`
	UUID      string   `json:"uuid"`
	Text      string   `json:"text"`
	Score     float64  `json:"score"`
	Tags      []string `json:"tags"`
	CreatedAt string   `json:"created_at"`
}

var (
	mu    sync.Mutex
	notes = []note{
		{1, uuid4(), "port to go", 1.0, []string{"work"}, rubyTime()},
		{2, uuid4(), "write tests", 2.5, []string{}, rubyTime()},
	}
	nextID = 3
	idPath = regexp.MustCompile(`^/api/notes/(\d+)$`) // Ruby: %r{\A/api/notes/(\d+)\z}
)

func rubyTime() string { return time.Now().UTC().Format("2006-01-02T15:04:05.000Z") } // iso8601(3)

func uuid4() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	h := hex.EncodeToString(b)
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// WEBrick's mount_proc only serves GET, HEAD and POST; anything else gets this page.
const webrick405 = "<!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.0//EN\">\n<HTML>\n  <HEAD><TITLE>Method Not Allowed</TITLE></HEAD>\n  <BODY>\n    <H1>Method Not Allowed</H1>\n    unsupported method '%s'.\n    <HR>\n    <ADDRESS>\n     WEBrick/1.9.2 (Ruby/3.3.6/2024-11-05) at\n     %s\n    </ADDRESS>\n  </BODY>\n</HTML>\n"

func notesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "text/html; charset=ISO-8859-1")
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprintf(w, webrick405, r.Method, r.Host)
		return
	}
	m := idPath.FindStringSubmatch(r.URL.Path)
	mu.Lock()
	defer mu.Unlock()
	switch {
	case m == nil && r.Method == http.MethodPost:
		var in struct {
			Text string   `json:"text"`
			Tags []string `json:"tags"`
		}
		json.NewDecoder(r.Body).Decode(&in) // Ruby: JSON.parse rescue {}
		if in.Text == "" {
			writeJSON(w, 400, map[string]string{"error": "text is required"})
			return
		}
		if in.Tags == nil {
			in.Tags = []string{}
		}
		n := note{nextID, uuid4(), in.Text, 0.0, in.Tags, rubyTime()}
		nextID++
		notes = append(notes, n)
		w.Header().Set("Location", "http://"+r.Host+"/api/notes/"+strconv.Itoa(n.ID))
		writeJSON(w, 201, n)
	case m == nil: // also /api/notes/abc: the Ruby regex fails and it lists
		list := notes
		if tag, ok := r.URL.Query()["tag"]; ok {
			list = []note{}
			for _, n := range notes {
				if slices.Contains(n.Tags, tag[0]) {
					list = append(list, n)
				}
			}
		}
		writeJSON(w, 200, map[string]any{"notes": list, "total": len(list)})
	case r.Method == http.MethodGet:
		id, _ := strconv.Atoi(m[1])
		for _, n := range notes {
			if n.ID == id {
				writeJSON(w, 200, n)
				return
			}
		}
		writeJSON(w, 404, map[string]string{"error": fmt.Sprintf("note %d not found", id)})
	default: // POST to /api/notes/{id}
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
	}
}

func registerNotes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /old-notes", func(w http.ResponseWriter, r *http.Request) {
		w.Header()["Content-Type"] = nil // WEBrick sends none; stop Go from sniffing one
		w.Header().Set("Location", "/api/notes")
		w.WriteHeader(http.StatusMovedPermanently)
		w.Write([]byte("<HTML><A HREF=\"/api/notes\">/api/notes</A>.</HTML>\n"))
	})
	mux.HandleFunc("/api/notes", notesHandler)
	mux.HandleFunc("/api/notes/", notesHandler)
}
