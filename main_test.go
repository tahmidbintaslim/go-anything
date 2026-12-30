package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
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
	rec := httptest.NewServer(newRecorder(u, dir, 0, false, nil))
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
	if res, err := runVerify(legacy.URL, fixtures, defaultConfig, nil, nil, &out); err != nil || res.failed != 0 {
		t.Fatalf("legacy should match itself, %d failed: %v\n%s", res.failed, err, &out)
	}

	// A port that changes one field must fail and name the JSON path.
	port := httptest.NewServer(app("gadget"))
	defer port.Close()
	out.Reset()
	res, _ := runVerify(port.URL, fixtures, defaultConfig, nil, nil, &out)
	if res.failed != 1 || !strings.Contains(out.String(), `body.name: expected "widget", got "gadget"`) {
		t.Fatalf("want one failure naming body.name, got %d:\n%s", res.failed, &out)
	}

	// Ignoring the key makes it pass.
	cfg := defaultConfig
	cfg.IgnoreJSONKeys = []string{"name"}
	if res, _ := runVerify(port.URL, fixtures, cfg, nil, nil, io.Discard); res.failed != 0 {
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
	rec := httptest.NewServer(newRecorder(u, dir, 0, false, nil))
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
	if res, _ := runVerify(legacy.URL, fixtures, defaultConfig, nil, nil, io.Discard); res.failed != 1 {
		t.Fatalf("replay without credentials should fail")
	}
	extra := http.Header{}
	headerFlag(extra).Set("Authorization: Bearer test")
	var out bytes.Buffer
	if res, _ := runVerify(legacy.URL, fixtures, defaultConfig, extra, nil, &out); res.failed != 0 {
		t.Fatalf("replay with -H should pass:\n%s", &out)
	}
}

func TestBodySecretsRedacted(t *testing.T) {
	var n atomic.Int64
	legacy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A fresh token every call: the REDACTED wildcard must absorb it on replay.
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"user":{"id":9007199254740993,"access_token":"tok%d"},"ok":true}`, n.Add(1))
	}))
	defer legacy.Close()
	dir := t.TempDir()
	u, _ := url.Parse(legacy.URL)
	rec := httptest.NewServer(newRecorder(u, dir, 0, false, nil))
	defer rec.Close()

	resp, err := http.Post(rec.URL+"/login", "application/x-www-form-urlencoded", strings.NewReader("user=bob&password=hunter2"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	fixtures, _ := loadFixtures(dir)
	raw, _ := json.Marshal(fixtures)
	if strings.Contains(string(raw), "hunter2") || strings.Contains(string(raw), "tok1") {
		t.Fatalf("secret reached the fixture: %s", raw)
	}
	if !strings.Contains(string(fixtures[0].Body), "user=bob") {
		t.Fatalf("non-secret form field lost: %s", fixtures[0].Body)
	}
	if !strings.Contains(string(fixtures[0].Expected.Body), "9007199254740993") {
		t.Fatalf("big integer not kept exactly: %s", fixtures[0].Expected.Body)
	}
	if res, _ := runVerify(legacy.URL, fixtures, defaultConfig, nil, nil, io.Discard); res.failed != 0 {
		t.Fatalf("redacted token should match any value")
	}
}

func TestExactNumbers(t *testing.T) {
	for _, c := range []struct {
		want, got string
		same      bool
	}{
		{`{"n":1}`, `{"n":1.0}`, true},
		{`{"n":9007199254740993}`, `{"n":9007199254740992}`, false}, // equal as float64
		{`{"n":0.1}`, `{"n":1e-1}`, true},
	} {
		if d := compareBodies([]byte(c.want), []byte(c.got), nil, nil); (d == "") != c.same {
			t.Errorf("%s vs %s: diff %q", c.want, c.got, d)
		}
	}
}

func TestLocationNormalized(t *testing.T) {
	// Legacy redirects with an absolute URL to itself; the port uses a relative one.
	legacy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "http://"+r.Host+"/home")
		w.WriteHeader(http.StatusFound)
	}))
	defer legacy.Close()
	port := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "/home")
		w.WriteHeader(http.StatusFound)
	}))
	defer port.Close()
	dir := t.TempDir()
	u, _ := url.Parse(legacy.URL)
	rec := httptest.NewServer(newRecorder(u, dir, 0, false, nil))
	defer rec.Close()

	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Get(rec.URL + "/old")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	fixtures, _ := loadFixtures(dir)
	if got := fixtures[0].Expected.Headers.Get("Location"); got != "/home" {
		t.Fatalf("recorded Location %q, want /home", got)
	}
	var out bytes.Buffer
	for _, target := range []string{legacy.URL, port.URL} {
		if res, _ := runVerify(target, fixtures, defaultConfig, nil, nil, &out); res.failed != 0 {
			t.Fatalf("%s should match:\n%s", target, &out)
		}
	}
}

func TestFillSecrets(t *testing.T) {
	s := secretFlag{}
	s.Set("password=test-pass")
	form := newSession(s).fill([]byte("password=REDACTED&user=bob"), "application/x-www-form-urlencoded")
	js := newSession(s).fill([]byte(`{"login":{"password":"REDACTED"},"password2":"x"}`), "application/json")
	if string(form) != "password=test-pass&user=bob" || !strings.Contains(string(js), `"password":"test-pass"`) {
		t.Fatalf("form %s, json %s", form, js)
	}
	// A field that was not redacted keeps its recorded value.
	if got := newSession(secretFlag{"token": "x"}).fill([]byte(`{"password":"REDACTED","token":"keep"}`), "application/json"); !strings.Contains(string(got), `"keep"`) {
		t.Fatalf("overwrote a non-redacted field: %s", got)
	}
}

func TestMatchRoute(t *testing.T) {
	for _, c := range []struct {
		uri, route string
		want       bool
	}{
		{"/", "/", true}, {"/?x=1", "/", true}, {"/api/todos", "/", false},
		{"/api/todos", "/api/todos", true}, {"/api/todos/1", "/api/todos", true},
		{"/api/todos?done=true", "/api/todos", true}, {"/api/todos", "/api/todo", false},
		{"/api/todos/1", "/api/todos/", true}, {"/api", "/api/todos", false},
	} {
		if got := matchRoute(c.uri, c.route); got != c.want {
			t.Errorf("matchRoute(%q, %q) = %v", c.uri, c.route, got)
		}
	}
}

// A legacy app that echoes its Host header must replay identically, both directly and
// through a front door that proxies the request the way the generated main.go does.
func TestHostEchoReplays(t *testing.T) {
	legacy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "<address>served by %s</address>", r.Host)
	}))
	defer legacy.Close()
	dir := t.TempDir()
	u, _ := url.Parse(legacy.URL)
	rec := httptest.NewServer(newRecorder(u, dir, 0, false, nil))
	defer rec.Close()
	resp, err := http.Get(rec.URL + "/missing")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	fixtures, _ := loadFixtures(dir)
	if fixtures[0].Host != u.Host || !strings.Contains(string(fixtures[0].Expected.Body), u.Host) {
		t.Fatalf("legacy should see its own host: %+v", fixtures[0])
	}
	front := httptest.NewServer(httputil.NewSingleHostReverseProxy(u))
	defer front.Close()
	for _, target := range []string{legacy.URL, front.URL} {
		var out bytes.Buffer
		if res, _ := runVerify(target, fixtures, defaultConfig, nil, nil, &out); res.failed != 0 {
			t.Fatalf("%s should match:\n%s", target, &out)
		}
	}
}

// A legacy response without Content-Type must reach the client without one: Go would
// otherwise sniff and add "text/html; charset=utf-8" on the way through the proxy.
func TestRecorderAddsNoContentType(t *testing.T) {
	legacy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header()["Content-Type"] = nil
		w.Write([]byte("<HTML>plain</HTML>"))
	}))
	defer legacy.Close()
	u, _ := url.Parse(legacy.URL)
	rec := httptest.NewServer(newRecorder(u, t.TempDir(), 0, false, nil))
	defer rec.Close()
	resp, err := http.Get(rec.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if ct, ok := resp.Header["Content-Type"]; ok {
		t.Fatalf("proxy added Content-Type %q", ct)
	}
}

// A 103 Early Hints before the real response must not become the recorded status.
func TestRecordIgnoresInformationalStatus(t *testing.T) {
	legacy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Link", "</app.css>; rel=preload")
		w.WriteHeader(http.StatusEarlyHints)
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("made"))
	}))
	defer legacy.Close()
	u, _ := url.Parse(legacy.URL)
	dir := t.TempDir()
	rec := httptest.NewServer(newRecorder(u, dir, 0, false, nil))
	defer rec.Close()
	resp, err := http.Get(rec.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	fixtures, err := loadFixtures(dir)
	if err != nil || len(fixtures) != 1 {
		t.Fatalf("fixtures: %v, %d", err, len(fixtures))
	}
	if got := fixtures[0].Expected.Status; got != http.StatusCreated {
		t.Fatalf("recorded status %d, want 201", got)
	}
}
