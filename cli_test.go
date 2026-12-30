package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseTarget(t *testing.T) {
	for _, bad := range []string{"", "localhost:8000", "http://", "/api", "://x"} {
		if _, err := parseTarget(bad); err == nil {
			t.Errorf("parseTarget(%q) accepted a URL with no scheme or host", bad)
		}
	}
	u, err := parseTarget("http://localhost:8000/base")
	if err != nil || u.Host != "localhost:8000" || u.Scheme != "http" {
		t.Fatalf("parseTarget rejected a valid URL: %v %v", u, err)
	}
}

func TestInitWritesProject(t *testing.T) {
	out := t.TempDir()
	if err := initCmd([]string{"--legacy", "http://localhost:8000", "--module", "example.com/shop", "--out", out}); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if got := read("go.mod"); !strings.HasPrefix(got, "module example.com/shop\n") {
		t.Errorf("go.mod does not use the --module path:\n%s", got)
	}
	for _, name := range []string{"main.go", "routes.go", "CLAUDE.md", "AGENTS.md", ".cursorrules"} {
		body := read(name)
		if strings.Contains(body, "{{LEGACY_URL}}") {
			t.Errorf("%s still has the {{LEGACY_URL}} placeholder", name)
		}
	}
	if !strings.Contains(read("main.go"), "http://localhost:8000") {
		t.Errorf("main.go does not point at the legacy URL")
	}
	if read("CLAUDE.md") != read("AGENTS.md") || read("AGENTS.md") != read(".cursorrules") {
		t.Errorf("agent guides differ; init writes one guide under three names")
	}
	var cfg Config
	if err := json.Unmarshal([]byte(read(".go-anything/config.json")), &cfg); err != nil {
		t.Fatalf("config.json is not valid JSON: %v", err)
	}
	if !reflect.DeepEqual(cfg, defaultConfig) {
		t.Errorf("config.json = %+v, want the defaults %+v", cfg, defaultConfig)
	}
	if got := read(".gitignore"); got != "/app\n*.log\n" {
		t.Errorf(".gitignore = %q", got)
	}
}

func TestInitNeverOverwrites(t *testing.T) {
	out := t.TempDir()
	keep := []byte("module mine\n")
	if err := os.WriteFile(filepath.Join(out, "go.mod"), keep, 0o644); err != nil {
		t.Fatal(err)
	}
	err := initCmd([]string{"--legacy", "http://localhost:8000", "--out", out})
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("init over an existing go.mod: want an 'already exists' error, got %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(out, "go.mod")); !bytes.Equal(b, keep) {
		t.Errorf("init changed the existing go.mod")
	}
	entries, _ := os.ReadDir(out)
	if len(entries) != 1 {
		t.Errorf("a refused init left files behind: %v", entries)
	}
}

func TestInitKeepsExistingGitignore(t *testing.T) {
	out := t.TempDir()
	mine := []byte("node_modules/\n")
	if err := os.WriteFile(filepath.Join(out, ".gitignore"), mine, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := initCmd([]string{"--legacy", "http://localhost:8000", "--out", out}); err != nil {
		t.Fatalf("an existing .gitignore must not block init: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(out, ".gitignore")); !bytes.Equal(b, mine) {
		t.Errorf("init changed the existing .gitignore to %q", b)
	}
}

func TestInitRejectsBadLegacyURL(t *testing.T) {
	out := t.TempDir()
	if err := initCmd([]string{"--legacy", "localhost:8000", "--out", out}); err == nil {
		t.Fatal("init accepted a legacy URL with no scheme")
	}
	if entries, _ := os.ReadDir(out); len(entries) != 0 {
		t.Errorf("a rejected init wrote files: %v", entries)
	}
}

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()

	cfg, err := loadConfig(filepath.Join(dir, "missing.json"))
	if err != nil || !reflect.DeepEqual(cfg, defaultConfig) {
		t.Fatalf("a missing config should give the defaults, got %+v (%v)", cfg, err)
	}

	partial := filepath.Join(dir, "partial.json")
	os.WriteFile(partial, []byte(`{"ignore_json_keys":["updated_at"]}`), 0o644)
	cfg, err = loadConfig(partial)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg.IgnoreJSONKeys, []string{"updated_at"}) {
		t.Errorf("ignore_json_keys = %v", cfg.IgnoreJSONKeys)
	}
	if !reflect.DeepEqual(cfg.Masks, defaultConfig.Masks) || !reflect.DeepEqual(cfg.CompareHeaders, defaultConfig.CompareHeaders) {
		t.Errorf("keys missing from the file should keep their defaults, got %+v", cfg)
	}

	broken := filepath.Join(dir, "broken.json")
	os.WriteFile(broken, []byte(`{"masks": [`), 0o644)
	if _, err := loadConfig(broken); err == nil || !strings.Contains(err.Error(), broken) {
		t.Errorf("a broken config should fail and name the file, got %v", err)
	}
}

// Loading a config must not change the defaults that init writes and later loads fall back to.
func TestLoadConfigLeavesDefaultsAlone(t *testing.T) {
	before := append([]string(nil), defaultConfig.Masks...)
	beforeHeaders := append([]string(nil), defaultConfig.CompareHeaders...)
	p := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(p, []byte(`{"masks":["x"],"compare_headers":["X-Custom"]}`), 0o644)
	if _, err := loadConfig(p); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(defaultConfig.Masks, before) || !reflect.DeepEqual(defaultConfig.CompareHeaders, beforeHeaders) {
		t.Fatalf("loadConfig changed the defaults: masks %q, headers %q", defaultConfig.Masks, defaultConfig.CompareHeaders)
	}
}

func TestLastSeq(t *testing.T) {
	dir := t.TempDir()
	if n, err := lastSeq(dir); err != nil || n != 0 {
		t.Fatalf("empty dir: got %d (%v), want 0", n, err)
	}
	for _, name := range []string{"000003-GET-a.json", "000010-POST-b.json", "notes.json", "000020-GET-c.txt"} {
		os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o600)
	}
	if n, err := lastSeq(dir); err != nil || n != 10 {
		t.Fatalf("got %d (%v), want 10 from the highest numbered fixture", n, err)
	}
}

// A second recording session numbers its fixtures after the first, so nothing is overwritten.
func TestRecordingAppends(t *testing.T) {
	legacy := httptest.NewServer(app("widget"))
	defer legacy.Close()
	u, _ := url.Parse(legacy.URL)
	dir := t.TempDir()
	for session := 0; session < 2; session++ {
		start, err := lastSeq(dir)
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewServer(newRecorder(u, dir, start, false, nil))
		resp, err := http.Get(rec.URL + "/api/item")
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		rec.Close()
	}
	fixtures, err := loadFixtures(dir)
	if err != nil || len(fixtures) != 2 {
		t.Fatalf("want 2 fixtures after two sessions, got %d (%v)", len(fixtures), err)
	}
	if !strings.HasPrefix(fixtures[0].ID, "000001-") || !strings.HasPrefix(fixtures[1].ID, "000002-") {
		t.Fatalf("fixture IDs %q, %q: want 000001 then 000002", fixtures[0].ID, fixtures[1].ID)
	}
}

func TestFixtureName(t *testing.T) {
	cases := map[string]string{
		"/":                           "000007-GET-root",
		"/api/todos/1":                "000007-GET-api-todos-1",
		"/" + strings.Repeat("a", 80): "000007-GET-" + strings.Repeat("a", 60),
	}
	for path, want := range cases {
		if got := fixtureName(7, "GET", path); got != want {
			t.Errorf("fixtureName(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestHeaderAndSecretFlags(t *testing.T) {
	h := http.Header{}
	if err := headerFlag(h).Set("Authorization: Bearer test"); err != nil || h.Get("Authorization") != "Bearer test" {
		t.Errorf("-H did not add the header: %v %v", h, err)
	}
	if err := headerFlag(h).Set("no colon"); err == nil {
		t.Errorf("-H accepted a value with no colon")
	}
	s := secretFlag{}
	if err := s.Set("password=a=b"); err != nil || s["password"] != "a=b" {
		t.Errorf("--secret split on the wrong '=': %v %v", s, err)
	}
	for _, bad := range []string{"password", "=value"} {
		if err := s.Set(bad); err == nil {
			t.Errorf("--secret accepted %q", bad)
		}
	}
}

// verify is the command CI runs, so test it end to end: flags, config, --only and the exit error.
func TestVerifyCommand(t *testing.T) {
	legacy := httptest.NewServer(app("widget"))
	defer legacy.Close()
	u, _ := url.Parse(legacy.URL)
	dir := t.TempDir()
	rec := httptest.NewServer(newRecorder(u, dir, 0, false, nil))
	for _, p := range []string{"/api/item", "/missing"} {
		resp, err := http.Get(rec.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	rec.Close()
	noConfig := filepath.Join(t.TempDir(), "none.json")

	var out bytes.Buffer
	if err := verify([]string{"--target", legacy.URL + "/", "--dir", dir, "--config", noConfig}, &out); err != nil {
		t.Fatalf("legacy app should pass its own recording: %v\n%s", err, &out)
	}
	if !strings.Contains(out.String(), "2/2 fixtures matched") {
		t.Errorf("summary missing:\n%s", &out)
	}

	port := httptest.NewServer(app("gadget"))
	defer port.Close()
	out.Reset()
	err := verify([]string{"--target", port.URL, "--dir", dir, "--config", noConfig}, &out)
	if !errors.Is(err, errParity) || !strings.Contains(out.String(), "FAIL GET /api/item") {
		t.Fatalf("a changed field should fail with errParity, got %v\n%s", err, &out)
	}

	out.Reset()
	if err := verify([]string{"--target", port.URL, "--dir", dir, "--config", noConfig, "--only", "/missing"}, &out); err != nil {
		t.Fatalf("--only /missing should replay just the matching 404: %v\n%s", err, &out)
	}
	if !strings.Contains(out.String(), "1/1 fixtures matched") {
		t.Errorf("--only did not narrow the replay:\n%s", &out)
	}

	cfg := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(cfg, []byte(`{"ignore_json_keys":["name"]}`), 0o644)
	if err := verify([]string{"--target", port.URL, "--dir", dir, "--config", cfg}, io.Discard); err != nil {
		t.Errorf("the config's ignore_json_keys was not applied: %v", err)
	}

	if err := verify([]string{"--target", port.URL, "--dir", dir, "--config", noConfig, "--only", "/nope"}, io.Discard); err == nil || !strings.Contains(err.Error(), "no fixtures") {
		t.Errorf("--only with no match should say there are no fixtures, got %v", err)
	}
	if err := verify([]string{"--target", "localhost:8080", "--dir", dir}, io.Discard); err == nil {
		t.Errorf("verify accepted a target with no scheme")
	}
}
