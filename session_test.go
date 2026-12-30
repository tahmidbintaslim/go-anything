package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// shop behaves like a Django app: a fresh CSRF token on every page, an Origin check, a
// session cookie, absolute redirects and a validator that would answer 304.
func shop() http.Handler {
	n, live := 0, map[string]bool{}
	fresh := func(kind string) string { n++; v := fmt.Sprintf("%s%d", kind, n); live[v] = true; return v }
	mux := http.NewServeMux()
	page := func(w http.ResponseWriter, body string) {
		tok := fresh("csrf")
		http.SetCookie(w, &http.Cookie{Name: "csrftoken", Value: tok, Domain: "shop.example"})
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<form method="post"><input type="hidden" name="csrfmiddlewaretoken" value="%s">%s</form>`, tok, body)
	}
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) { page(w, "log in") })
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("csrftoken")
		if err != nil || c.Value != r.FormValue("csrfmiddlewaretoken") || !live[c.Value] || r.Header.Get("Origin") != "http://"+r.Host {
			http.Error(w, "CSRF", http.StatusForbidden)
			return
		}
		if r.FormValue("password") != "hunter2" {
			http.Error(w, "wrong password", http.StatusUnauthorized)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "sessionid", Value: fresh("sess")})
		w.Header().Set("Location", "http://"+r.Host+"/orders")
		w.WriteHeader(http.StatusFound)
	})
	mux.HandleFunc("GET /orders", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("sessionid"); err != nil || !live[c.Value] {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		if r.Header.Get("If-None-Match") != "" {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		page(w, "3 orders")
	})
	return mux
}

func browser(t *testing.T) *http.Client {
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Jar: jar}
}

func startRecorder(t *testing.T, legacy string, skip *regexp.Regexp) (string, string) {
	t.Helper()
	u, _ := url.Parse(legacy)
	dir := t.TempDir()
	rec := httptest.NewServer(newRecorder(u, dir, 0, false, skip))
	t.Cleanup(rec.Close)
	return rec.URL, dir
}

// Logging in through the recorder must work, stay on the recorder, and replay against a
// restarted app, whose sessions and CSRF tokens are all new.
func TestLoginRecordsAndReplays(t *testing.T) {
	legacy := httptest.NewServer(shop())
	defer legacy.Close()
	rec, dir := startRecorder(t, legacy.URL, nil)
	c := browser(t)
	resp, err := c.Get(rec + "/login")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	tok := regexp.MustCompile(`value="([^"]+)"`).FindSubmatch(body)[1]
	form := url.Values{"csrfmiddlewaretoken": {string(tok)}, "user": {"ann"}, "password": {"hunter2"}}
	req, _ := http.NewRequest("POST", rec+"/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", rec)
	resp, err = c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got := resp.Request.URL.String(); resp.StatusCode != 200 || got != rec+"/orders" {
		t.Fatalf("login through the recorder ended at %s with %d", got, resp.StatusCode)
	}
	req, _ = http.NewRequest("GET", rec+"/orders", nil)
	req.Header.Set("If-None-Match", `"x"`)
	resp, err = c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	fixtures, _ := loadFixtures(dir)
	if len(fixtures) != 4 || fixtures[3].Expected.Status != 200 {
		t.Fatalf("want 4 fixtures and a full page for the revalidated one: %+v", fixtures)
	}
	raw, _ := json.Marshal(fixtures[1])
	if strings.Contains(string(raw), "hunter2") || strings.Contains(string(raw), "sess") && !strings.Contains(string(raw), redacted) {
		t.Fatalf("secret in fixture: %s", raw)
	}

	restarted := httptest.NewServer(shop())
	defer restarted.Close()
	http.Get(restarted.URL + "/login") // shifts the counters, so no token repeats
	run := func(args ...string) (string, error) {
		var out bytes.Buffer
		err := verify(append([]string{"--target", restarted.URL, "--dir", dir, "--config", "none.json"}, args...), &out)
		return out.String(), err
	}
	if out, err := run("--secret", "password=hunter2"); err != nil {
		t.Fatalf("sign-in did not replay: %v\n%s", err, out)
	}
	out, err := run("--secret", "password=hunter2", "--only", "/orders")
	if err != nil || !strings.Contains(out, "2/2 fixtures matched") || !strings.Contains(out, "to sign in") {
		t.Fatalf("--only on a page behind a login: %v\n%s", err, out)
	}
	if out, err := run(); !errors.Is(err, errParity) || !strings.Contains(out, "--secret password=<value>") {
		t.Fatalf("a missing --secret should be explained: %v\n%s", err, out)
	}
}

func TestBearerTokenReplays(t *testing.T) {
	n := 0
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			n++
			fmt.Fprintf(w, `{"access_token":"t%d"}`, n)
			return
		}
		fmt.Fprintf(w, `{"ok":%t}`, r.Header.Get("Authorization") == fmt.Sprintf("Bearer t%d", n))
	}))
	defer api.Close()
	rec, dir := startRecorder(t, api.URL, nil)
	resp, err := http.Post(rec+"/token", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	req, _ := http.NewRequest("GET", rec+"/me", nil)
	req.Header.Set("Authorization", "Bearer t1")
	if resp, err = http.DefaultClient.Do(req); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	var out bytes.Buffer
	fixtures, _ := loadFixtures(dir)
	if res, _ := runVerify(api.URL, fixtures, defaultConfig, nil, nil, &out); res.failed != 0 {
		t.Fatalf("the token the target returned was not used:\n%s", &out)
	}
}

func TestMultipartSecrets(t *testing.T) {
	body := "--b\r\nContent-Disposition: form-data; name=\"password\"\r\n\r\nhunter2\r\n--b\r\nContent-Disposition: form-data; name=\"f\"; filename=\"a.txt\"\r\nContent-Type: text/plain\r\n\r\npassword\r\n--b--\r\n"
	ct := `multipart/form-data; boundary=b`
	got := redactBody([]byte(body), ct)
	if want := strings.Replace(body, "hunter2", redacted, 1); string(got) != want {
		t.Fatalf("got %q", got)
	}
	if back := newSession(secretFlag{"password": "hunter2"}).fill(got, ct); string(back) != body {
		t.Fatalf("fill: %q", back)
	}
}

func TestSessionForgetsDeletedCookies(t *testing.T) {
	s := newSession(nil)
	s.learn(Response{Headers: http.Header{"Set-Cookie": {"a=1", "b=2"}}})
	s.learn(Response{Headers: http.Header{"Set-Cookie": {"a=; Max-Age=0"}}})
	req, _ := http.NewRequest("GET", "http://x/", nil)
	s.apply(req, http.Header{"Cookie": {redacted}})
	if got := req.Header.Get("Cookie"); got != "b=2" {
		t.Fatalf("Cookie = %q", got)
	}
	anon, _ := http.NewRequest("GET", "http://x/", nil)
	s.apply(anon, http.Header{})
	if anon.Header.Get("Cookie") != "" {
		t.Fatal("an anonymous request got a cookie")
	}
}

// Rails renders a per-form token and a page-wide meta token; the meta one fits any form.
func TestCSRFMetaWins(t *testing.T) {
	s := newSession(nil)
	s.learn(Response{Body: []byte(`<meta name="csrf-token" content="page&#43;1"><input type='hidden' name='authenticity_token' value='form1'>`)})
	if s.csrf != "page+1" {
		t.Fatalf("csrf = %q", s.csrf)
	}
	if got := s.fill([]byte("authenticity_token=old"), "application/x-www-form-urlencoded"); string(got) != "authenticity_token=page%2B1" {
		t.Fatalf("fill = %s", got)
	}
}

// Hand-written PHP forms often leave attributes unquoted.
func TestCSRFUnquotedAttributes(t *testing.T) {
	page := []byte(`<input type=hidden name=_token value="abc123"><input name=csrf_token value=def456>`)
	if got := string(maskCSRF(page)); strings.Contains(got, "abc123") || strings.Contains(got, "def456") {
		t.Fatalf("not masked: %s", got)
	}
	s := newSession(nil)
	s.learn(Response{Body: page[:50]})
	if s.csrf != "abc123" {
		t.Fatalf("csrf = %q", s.csrf)
	}
}

func TestEveryDifferenceListed(t *testing.T) {
	d := compareBodies([]byte(`{"a":1,"b":[1,2],"c":3}`), []byte(`{"a":2,"b":[1,9],"d":4}`), nil, nil)
	for _, want := range []string{"body.a:", "body.b[1]:", "body.c: missing", "body.d: unexpected"} {
		if !strings.Contains(d, want) {
			t.Errorf("%q not reported in:\n%s", want, d)
		}
	}
	long := `[` + strings.Repeat("1,", 30) + `1]`
	if d := compareBodies([]byte(long), []byte(strings.ReplaceAll(long, "1", "2")), nil, nil); !strings.Contains(d, "and 21 more") {
		t.Errorf("long diff not capped:\n%s", d)
	}
}

func TestRouteName(t *testing.T) {
	for in, want := range map[string]string{
		"/": "/", "/api/todos/7?x=1": "/api/todos/{id}", "/v1/users": "/v1/users",
		"/o/550e8400-e29b-41d4-a716-446655440000/items": "/o/{id}/items",
	} {
		if got := routeName(in); got != want {
			t.Errorf("routeName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRecordSkip(t *testing.T) {
	legacy := httptest.NewServer(app("widget"))
	defer legacy.Close()
	rec, dir := startRecorder(t, legacy.URL, regexp.MustCompile(`\.css$`))
	for _, p := range []string{"/site.css", "/api/item"} {
		resp, err := http.Get(rec + p)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	if f, _ := loadFixtures(dir); len(f) != 1 || f[0].Path != "/api/item" {
		t.Fatalf("skip did not apply: %+v", f)
	}
}

func TestVerifyServerDown(t *testing.T) {
	dir := t.TempDir()
	if err := writeFixture(dir, Fixture{ID: "000001-GET-root", Method: "GET", Path: "/"}); err != nil {
		t.Fatal(err)
	}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	ln.Close()
	var out bytes.Buffer
	err := verify([]string{"--target", "http://" + addr, "--dir", dir}, &out)
	if err == nil || !strings.Contains(err.Error(), "Is it running?") || out.Len() != 0 {
		t.Fatalf("want one plain error, got %v and %q", err, &out)
	}
}

func TestDemo(t *testing.T) {
	var out bytes.Buffer
	if err := demo(&out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"body.price: missing", "4/5 fixtures matched", "5/5 fixtures matched", "1 of 4 routes answered by Go"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("demo output lacks %q:\n%s", want, &out)
		}
	}
}

// The generated project must build, proxy, and tell verify who answered, so a route
// nobody ported cannot pass --ported.
func TestGeneratedFrontDoor(t *testing.T) {
	legacy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "hi") }))
	defer legacy.Close()
	rec, dir := startRecorder(t, legacy.URL, nil)
	for _, p := range []string{"/a", "/b"} {
		resp, err := http.Get(rec + p)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	proj := t.TempDir()
	if err := initCmd([]string{"--legacy", legacy.URL, "--out", proj}); err != nil {
		t.Fatal(err)
	}
	routes := `package main

import ("fmt"; "net/http")

func registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /a", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "hi") })
}
`
	if err := os.WriteFile(filepath.Join(proj, "routes.go"), []byte(routes), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(proj, "app.exe")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = proj
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("generated project does not build: %v\n%s", err, out)
	}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	ln.Close()
	srv := exec.Command(bin)
	srv.Env = append(os.Environ(), "ADDR="+addr)
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { srv.Process.Kill(); srv.Wait() }()
	for i := 0; i < 100; i++ {
		if c, err := net.Dial("tcp", addr); err == nil {
			c.Close()
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	run := func(args ...string) (string, error) {
		var out bytes.Buffer
		err := verify(append([]string{"--target", "http://" + addr, "--dir", dir, "--config", "none.json"}, args...), &out)
		return out.String(), err
	}
	if out, err := run(); err != nil || !strings.Contains(out, "1 of 2 routes answered by Go") {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := run("--ported", "--only", "/a"); err != nil {
		t.Fatalf("/a is ported: %v\n%s", err, out)
	}
	if out, err := run("--ported", "--only", "/b"); !errors.Is(err, errParity) {
		t.Fatalf("/b is not ported, --ported must fail: %v\n%s", err, out)
	}
	if err := verify([]string{"--target", legacy.URL, "--dir", dir, "--config", "none.json", "--ported"}, io.Discard); err == nil || errors.Is(err, errParity) {
		t.Fatalf("--ported against a server that does not say who answered: %v", err)
	}
}
