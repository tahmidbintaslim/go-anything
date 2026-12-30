package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ../check.sh is the real test: it compares every answer with json-server's own.
func TestServer(t *testing.T) {
	file := filepath.Join(t.TempDir(), "db.json")
	os.WriteFile(file, []byte(`{"posts":[{"id":1,"views":5},{"id":2,"views":50}],"comments":[{"id":1,"postId":1},{"id":2,"postId":2}]}`), 0o644)
	s, err := open(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		method, path, body string
		status             int
		want               string
	}{
		{"GET", "/posts?views_gte=10", "", 200, `[{"id":2,"views":50}]`},
		{"GET", "/posts?_sort=views&_order=desc&_limit=1", "", 200, `[{"id":2,"views":50}]`},
		{"GET", "/posts/1?_embed=comments", "", 200, `{"id":1,"views":5,"comments":[{"id":1,"postId":1}]}`},
		{"GET", "/nope", "", 404, `{}`},
		{"POST", "/posts", `{"views":1e21}`, 201, `{"views":1e+21,"id":3}`},
		{"POST", "/posts", `{"id":3}`, 500, `Error:Insertfailed,duplicateid`},
		{"DELETE", "/posts/1", "", 200, `{}`},
		{"GET", "/comments", "", 200, `[{"id":2,"postId":2}]`}, // its post is gone, so comment 1 is too
	} {
		r := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if got := strings.Join(strings.Fields(w.Body.String()), ""); w.Code != tt.status || got != tt.want {
			t.Errorf("%s %s = %d %s, want %d %s", tt.method, tt.path, w.Code, got, tt.status, tt.want)
		}
	}
	saved, _ := os.ReadFile(file)
	if !strings.Contains(string(saved), "1e+21") || strings.Contains(string(saved), `"postId": 1`) {
		t.Errorf("saved file is %s", saved)
	}
}
