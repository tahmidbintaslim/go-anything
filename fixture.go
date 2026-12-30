package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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

// secretFields are body keys (JSON objects at any depth, or form fields) whose values
// are replaced with REDACTED. Names are compared lowercased with "_" and "-" removed.
var secretFields = map[string]bool{
	"password": true, "passwd": true, "secret": true, "clientsecret": true, "token": true,
	"accesstoken": true, "refreshtoken": true, "idtoken": true, "apikey": true,
	"privatekey": true, "cardnumber": true, "cvv": true, "ssn": true,
	"password1": true, "password2": true, "newpassword": true, "oldpassword": true,
	"passwordconfirmation": true, "confirmpassword": true, "currentpassword": true,
}

func isSecretField(k string) bool { return secretFields[fieldName(k)] || isCSRF(k) }

// redactBody blanks secret fields in JSON, urlencoded and multipart form bodies. Other bodies,
// and bodies with nothing to redact, are returned unchanged byte for byte.
func redactBody(b []byte, contentType string) []byte {
	return rewriteFields(b, contentType, func(k string, _ any) (any, bool) { return redacted, isSecretField(k) })
}

// partRE matches a multipart text field: headers up to the blank line, name, value.
var partRE = regexp.MustCompile(`(?s)^(\r\nContent-Disposition: form-data; name="([^"]+)"\r\n(?:Content-Type: text/[^\r\n]*\r\n)?\r\n)(.*)\r\n$`)

// rewriteFields replaces the value of every field (JSON keys at any depth, or form
// fields) for which repl returns true. Unchanged bodies come back byte for byte.
func rewriteFields(b []byte, contentType string, repl func(key string, val any) (any, bool)) []byte {
	mt, params, _ := mime.ParseMediaType(contentType)
	switch {
	case mt == "multipart/form-data" && params["boundary"] != "":
		// Text fields only: a part whose headers carry a filename is left alone.
		sep := []byte("--" + params["boundary"])
		parts := bytes.Split(b, sep)
		for i, p := range parts {
			m := partRE.FindSubmatch(p)
			if m == nil {
				continue
			}
			if v, ok := repl(string(m[2]), string(m[3])); ok {
				parts[i] = slices.Concat(m[1], []byte(fmt.Sprint(v)), []byte("\r\n"))
			}
		}
		return bytes.Join(parts, sep)
	case mt == "application/x-www-form-urlencoded":
		q, err := url.ParseQuery(string(b))
		changed := false
		for k, vs := range q {
			if v, ok := repl(k, vs[0]); ok {
				q[k] = []string{fmt.Sprint(v)}
				changed = true
			}
		}
		if err == nil && changed {
			return []byte(q.Encode())
		}
	case mt == "application/json" || strings.HasSuffix(mt, "+json"):
		v, err := decodeJSON(b)
		if err == nil && rewriteJSON(v, repl) {
			if out, err := json.Marshal(v); err == nil {
				return out
			}
		}
	}
	return b
}

func rewriteJSON(v any, repl func(string, any) (any, bool)) (changed bool) {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			if nv, ok := repl(k, x); ok {
				t[k] = nv
				changed = true
			} else if rewriteJSON(x, repl) {
				changed = true
			}
		}
	case []any:
		for _, x := range t {
			if rewriteJSON(x, repl) {
				changed = true
			}
		}
	}
	return changed
}

// decodeJSON keeps numbers as json.Number so big integers survive exactly.
func decodeJSON(b []byte) (any, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, fmt.Errorf("trailing data after JSON value")
	}
	return v, nil
}

// relLocation turns an absolute Location pointing at one of hosts into a relative
// one, so legacy's http://localhost:8000/x and the Go app's /x compare equal.
func relLocation(loc string, hosts ...string) string {
	u, err := url.Parse(loc)
	if err != nil || !u.IsAbs() {
		return loc
	}
	for _, h := range hosts {
		if strings.EqualFold(u.Host, h) {
			u.Scheme, u.Host, u.User = "", "", nil
			return u.String()
		}
	}
	return loc
}

// Fixture is one recorded request and the legacy app's response to it.
type Fixture struct {
	ID        string      `json:"id"`
	Method    string      `json:"method"`
	Path      string      `json:"path"`           // path plus raw query
	Host      string      `json:"host,omitempty"` // Host header the legacy app saw; replayed as-is
	Headers   http.Header `json:"headers"`
	Body      Body        `json:"body"`
	Expected  Response    `json:"expected"`
	LatencyMS int64       `json:"latency_ms"`

	setup bool // replayed by --only to sign in, not compared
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

var idSegment = regexp.MustCompile(`^(\d+|[0-9a-fA-F]{24,}|[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12})$`)

// routeName groups requests the way routes.go would: /api/todos/7?x=1 is /api/todos/{id}.
func routeName(requestURI string) string {
	path, _, _ := strings.Cut(requestURI, "?")
	segs := strings.Split(path, "/")
	for i, s := range segs {
		if idSegment.MatchString(s) {
			segs[i] = "{id}"
		}
	}
	return strings.Join(segs, "/")
}

func writeFixture(dir string, f Fixture) error {
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, f.ID+".json"), append(data, '\n'), 0o600) // recorded traffic can be sensitive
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
