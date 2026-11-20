package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

const defaultDir = ".go-anything/fixtures"

const redacted = "REDACTED"

// secretHeaders carry credentials; their values never reach a fixture file unless
// record runs with --keep-secrets.
var secretHeaders = []string{"Authorization", "Proxy-Authorization", "Cookie", "Set-Cookie", "X-Api-Key", "X-Auth-Token"}

func redact(h http.Header) {
	for _, k := range secretHeaders {
		if _, ok := h[k]; ok {
			h[k] = []string{redacted}
		}
	}
}

// Fixture is one recorded request and the legacy app's response to it.
type Fixture struct {
	ID        string      `json:"id"`
	Method    string      `json:"method"`
	Path      string      `json:"path"` // path plus raw query
	Headers   http.Header `json:"headers"`
	Body      Body        `json:"body"`
	Expected  Response    `json:"expected"`
	LatencyMS int64       `json:"latency_ms"`
}

type Response struct {
	Status  int         `json:"status"`
	Headers http.Header `json:"headers"`
	Body    Body        `json:"body"`
}

// Body keeps text readable in fixtures and falls back to {"base64": ...} for binary.
type Body []byte

func (b Body) MarshalJSON() ([]byte, error) {
	if utf8.Valid(b) {
		return json.Marshal(string(b))
	}
	return json.Marshal(map[string]string{"base64": base64.StdEncoding.EncodeToString(b)})
}

func (b *Body) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*b = Body(s)
		return nil
	}
	var bin struct {
		Base64 string `json:"base64"`
	}
	if err := json.Unmarshal(data, &bin); err != nil {
		return err
	}
	raw, err := base64.StdEncoding.DecodeString(bin.Base64)
	*b = raw
	return err
}

var nonSlug = regexp.MustCompile(`[^a-zA-Z0-9]+`)

// fixtureName is zero-padded so sorting file names gives recorded order.
func fixtureName(seq int64, method, path string) string {
	slug := strings.Trim(nonSlug.ReplaceAllString(path, "-"), "-")
	if len(slug) > 60 {
		slug = slug[:60]
	}
	if slug == "" {
		slug = "root"
	}
	return fmt.Sprintf("%06d-%s-%s", seq, method, slug)
}

func writeFixture(dir string, f Fixture) error {
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, f.ID+".json"), append(data, '\n'), 0o644)
}

func loadFixtures(dir string) ([]Fixture, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	out := make([]Fixture, 0, len(paths))
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		var f Fixture
		if err := json.Unmarshal(data, &f); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		out = append(out, f)
	}
	return out, nil
}

// lastSeq returns the highest sequence number in dir, so a new recording session
// appends instead of overwriting.
func lastSeq(dir string) (int64, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	var last int64
	for _, p := range paths {
		prefix, _, _ := strings.Cut(filepath.Base(p), "-")
		if n, err := strconv.ParseInt(prefix, 10, 64); err == nil && n > last {
			last = n
		}
	}
	return last, err
}
