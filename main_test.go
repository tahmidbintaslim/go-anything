package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// app is a tiny legacy server whose /api/item returns a fresh UUID and timestamp
// on every call, like a real one.
func app(name string) http.Handler {
	var calls atomic.Int64
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		switch r.URL.Path {
		case "/api/item":
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"id":"%08x-0000-4000-8000-%012x","created_at":"%s","name":%q,"tags":["a","b"]}`,
				n, n, time.Now().Add(time.Duration(n)*time.Hour).Format(time.RFC3339Nano), name)
		case "/echo":
			body, _ := io.ReadAll(r.Body)
			w.Write(body)
		default:
			http.NotFound(w, r)
		}
	})
}

func TestRecordThenVerify(t *testing.T) {
	legacy := httptest.NewServer(app("widget"))
	defer legacy.Close()
	dir := t.TempDir()
	u, _ := url.Parse(legacy.URL)
	rec := httptest.NewServer(newRecorder(u, dir, 0, false))
	defer rec.Close()

	for _, send := range []func() (*http.Response, error){
		func() (*http.Response, error) { return http.Get(rec.URL + "/api/item?x=1") },
		func() (*http.Response, error) {
			return http.Post(rec.URL+"/echo", "text/plain", strings.NewReader("hello"))
		},
		func() (*http.Response, error) { return http.Get(rec.URL + "/missing") },
	} {
		resp, err := send()
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}

	fixtures, err := loadFixtures(dir)
	if err != nil || len(fixtures) != 3 {
		t.Fatalf("want 3 fixtures, got %d (%v)", len(fixtures), err)
	}
	if fixtures[0].Path != "/api/item?x=1" || string(fixtures[1].Body) != "hello" || fixtures[2].Expected.Status != 404 {
		t.Fatalf("fixtures out of order or incomplete: %+v", fixtures)
	}

	// The legacy app must pass against its own recording: masks absorb the new UUID and timestamp.
	var out bytes.Buffer
	if n, err := runVerify(legacy.URL, fixtures, defaultConfig, nil, &out); err != nil || n != 0 {
		t.Fatalf("legacy should match itself, %d failed: %v\n%s", n, err, &out)
	}

	// A port that changes one field must fail and name the JSON path.
	port := httptest.NewServer(app("gadget"))
	defer port.Close()
	out.Reset()
	n, _ := runVerify(port.URL, fixtures, defaultConfig, nil, &out)
	if n != 1 || !strings.Contains(out.String(), `body.name: expected "widget", got "gadget"`) {
		t.Fatalf("want one failure naming body.name, got %d:\n%s", n, &out)
	}

	// Ignoring the key makes it pass.
	cfg := defaultConfig
	cfg.IgnoreJSONKeys = []string{"name"}
	if n, _ := runVerify(port.URL, fixtures, cfg, nil, io.Discard); n != 0 {
		t.Fatalf("ignored key still failed")
	}
}

func TestBinaryBodyRoundTrip(t *testing.T) {
	in := Body{0xff, 0x00, 0xfe}
	data, _ := json.Marshal(in)
	var out Body
	if err := json.Unmarshal(data, &out); err != nil || !bytes.Equal(in, out) {
		t.Fatalf("round trip: %s -> %v (%v)", data, out, err)
	}
}

func TestSecretsRedacted(t *testing.T) {
	legacy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "s3cret"})
		fmt.Fprint(w, "private")
	}))
	defer legacy.Close()
	dir := t.TempDir()
	u, _ := url.Parse(legacy.URL)
	rec := httptest.NewServer(newRecorder(u, dir, 0, false))
	defer rec.Close()

	req, _ := http.NewRequest("GET", rec.URL+"/me", nil)
	req.Header.Set("Authorization", "Bearer test")
	req.Header.Set("Cookie", "session=s3cret")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	fixtures, _ := loadFixtures(dir)
	raw, _ := json.Marshal(fixtures)
	if strings.Contains(string(raw), "s3cret") || strings.Contains(string(raw), "Bearer test") {
		t.Fatalf("secret reached the fixture: %s", raw)
	}

	// Without credentials the replay is unauthorized; -H supplies test ones.
	if n, _ := runVerify(legacy.URL, fixtures, defaultConfig, nil, io.Discard); n != 1 {
		t.Fatalf("replay without credentials should fail")
	}
	extra := http.Header{}
	headerFlag(extra).Set("Authorization: Bearer test")
	var out bytes.Buffer
	if n, _ := runVerify(legacy.URL, fixtures, defaultConfig, extra, &out); n != 0 {
		t.Fatalf("replay with -H should pass:\n%s", &out)
	}
}
