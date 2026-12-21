package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

var errParity = errors.New("parity check failed")

// Config holds the comparison rules, read from .go-anything/config.json.
type Config struct {
	CompareHeaders []string `json:"compare_headers"`  // response headers that must match
	IgnoreJSONKeys []string `json:"ignore_json_keys"` // object keys dropped at any depth
	Masks          []string `json:"masks"`            // regexes blanked in both bodies before comparing
}

var defaultConfig = Config{
	CompareHeaders: []string{"Content-Type", "Location"},
	IgnoreJSONKeys: []string{},
	Masks: []string{
		`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`, // UUIDs
		`\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:?\d{2})?`,         // ISO-8601 timestamps
	},
}

func loadConfig(path string) (Config, error) {
	// Copy the slices: json.Unmarshal reuses a slice's backing array, so decoding
	// into a plain copy of defaultConfig would overwrite the defaults themselves.
	cfg := Config{
		CompareHeaders: slices.Clone(defaultConfig.CompareHeaders),
		IgnoreJSONKeys: slices.Clone(defaultConfig.IgnoreJSONKeys),
		Masks:          slices.Clone(defaultConfig.Masks),
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

func verify(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	target := fs.String("target", "http://localhost:8080", "server to check against the fixtures")
	dir := fs.String("dir", defaultDir, "fixture directory")
	cfgPath := fs.String("config", ".go-anything/config.json", "comparison rules")
	only := fs.String("only", "", "replay only this route: /api/todos matches /api/todos and /api/todos/1, / matches only the root")
	extra := http.Header{}
	fs.Var(headerFlag(extra), "H", `request header added to every replay, e.g. -H "Authorization: Bearer test" (repeatable)`)
	secrets := secretFlag{}
	fs.Var(secrets, "secret", `value for a REDACTED request body field, e.g. --secret password=test-pass (repeatable)`)
	fs.Parse(args)

	if _, err := parseTarget(*target); err != nil {
		return err
	}
	cfg, err := loadConfig(*cfgPath)
	if err != nil {
		return err
	}
	fixtures, err := loadFixtures(*dir)
	if err != nil {
		return err
	}
	if *only != "" {
		kept := fixtures[:0]
		for _, f := range fixtures {
			if matchRoute(f.Path, *only) {
				kept = append(kept, f)
			}
		}
		fixtures = kept
	}
	if len(fixtures) == 0 {
		return fmt.Errorf("no fixtures in %s matching %q (run go-anything record first)", *dir, *only)
	}
	for i, f := range fixtures {
		fixtures[i].Body = fillSecrets(f.Body, f.Headers.Get("Content-Type"), secrets)
	}
	failed, err := runVerify(strings.TrimRight(*target, "/"), fixtures, cfg, extra, out)
	if err != nil {
		return err
	}
	if failed > 0 {
		return errParity
	}
	return nil
}

// runVerify replays fixtures in recorded order and reports every mismatch, not just
// the first, so an agent sees the whole picture in one run.
func runVerify(target string, fixtures []Fixture, cfg Config, extra http.Header, out io.Writer) (int, error) {
	masks := make([]*regexp.Regexp, 0, len(cfg.Masks))
	for _, m := range cfg.Masks {
		re, err := regexp.Compile(m)
		if err != nil {
			return 0, fmt.Errorf("mask %q: %w", m, err)
		}
		masks = append(masks, re)
	}
	client := &http.Client{
		Timeout: 30 * time.Second,
		// Recorded 3xx responses are compared as-is, not followed.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	failed := 0
	for _, f := range fixtures {
		got, err := replay(client, target, f, extra)
		var diff string
		if err != nil {
			diff = "request failed: " + err.Error()
		} else {
			diff = compare(f.Expected, got, cfg, masks)
		}
		if diff != "" {
			failed++
			fmt.Fprintf(out, "FAIL %s %s\n  %s\n", f.Method, f.Path, strings.ReplaceAll(diff, "\n", "\n  "))
		}
	}
	fmt.Fprintf(out, "%d/%d fixtures matched\n", len(fixtures)-failed, len(fixtures))
	return failed, nil
}

var skipReqHeaders = map[string]bool{"Host": true, "Content-Length": true, "Connection": true, "Accept-Encoding": true}

func replay(c *http.Client, target string, f Fixture, extra http.Header) (Response, error) {
	req, err := http.NewRequest(f.Method, target+f.Path, bytes.NewReader(f.Body))
	if err != nil {
		return Response{}, err
	}
	for k, vs := range f.Headers {
		if !skipReqHeaders[http.CanonicalHeaderKey(k)] && vs[0] != redacted {
			req.Header[k] = vs
		}
	}
	for k, vs := range extra {
		req.Header[k] = vs
	}
	if f.Host != "" {
		req.Host = f.Host // the front door passes it through, so legacy sees what it saw at record time
	}
	resp, err := c.Do(req)
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if loc := resp.Header.Get("Location"); loc != "" {
		resp.Header.Set("Location", relLocation(loc, req.URL.Host, f.Host))
	}
	return Response{Status: resp.StatusCode, Headers: resp.Header, Body: body}, err
}

// headerFlag collects repeated -H "Name: value" flags.
type headerFlag http.Header

func (h headerFlag) String() string { return "" }

func (h headerFlag) Set(s string) error {
	k, v, ok := strings.Cut(s, ":")
	if !ok {
		return fmt.Errorf(`want "Name: value", got %q`, s)
	}
	http.Header(h).Add(strings.TrimSpace(k), strings.TrimSpace(v))
	return nil
}

// matchRoute matches whole path segments, so /api/todo does not match /api/todos and
// / matches only the root, not every path.
func matchRoute(requestURI, route string) bool {
	path, _, _ := strings.Cut(requestURI, "?")
	route = strings.TrimSuffix(route, "/")
	return path == route || path == route+"/" || (route != "" && strings.HasPrefix(path, route+"/"))
}

// secretFlag collects repeated --secret name=value flags.
type secretFlag map[string]string

func (s secretFlag) String() string { return "" }

func (s secretFlag) Set(v string) error {
	k, val, ok := strings.Cut(v, "=")
	if !ok || k == "" {
		return fmt.Errorf("want name=value, got %q", v)
	}
	s[k] = val
	return nil
}

// fillSecrets puts test values back into fields record blanked, so login routes replay.
func fillSecrets(body []byte, contentType string, secrets secretFlag) []byte {
	if len(secrets) == 0 || !bytes.Contains(body, []byte(redacted)) {
		return body
	}
	return rewriteFields(body, contentType, func(k string, v any) (any, bool) {
		val, ok := secrets[k]
		return val, ok && v == redacted
	})
}

func compare(want, got Response, cfg Config, masks []*regexp.Regexp) string {
	var diffs []string
	if want.Status != got.Status {
		diffs = append(diffs, fmt.Sprintf("status: expected %d, got %d", want.Status, got.Status))
	}
	for _, h := range cfg.CompareHeaders {
		w, g := want.Headers.Get(h), got.Headers.Get(h)
		// "text/html; charset=UTF-8" and "text/html;charset=utf-8" are the same header.
		if !strings.EqualFold(strings.ReplaceAll(w, " ", ""), strings.ReplaceAll(g, " ", "")) {
			diffs = append(diffs, fmt.Sprintf("header %s: expected %q, got %q", h, w, g))
		}
	}
	if d := compareBodies(want.Body, got.Body, cfg.IgnoreJSONKeys, masks); d != "" {
		diffs = append(diffs, d)
	}
	return strings.Join(diffs, "\n")
}

func compareBodies(want, got []byte, ignore []string, masks []*regexp.Regexp) string {
	for _, re := range masks {
		want = re.ReplaceAll(want, []byte("<masked>"))
		got = re.ReplaceAll(got, []byte("<masked>"))
	}
	wj, werr := decodeJSON(want)
	gj, gerr := decodeJSON(got)
	if werr == nil && gerr == nil {
		drop := map[string]bool{}
		for _, k := range ignore {
			drop[k] = true
		}
		return jsonDiff("body", strip(wj, drop), strip(gj, drop))
	}
	if bytes.Equal(want, got) {
		return ""
	}
	i := 0
	for i < len(want) && i < len(got) && want[i] == got[i] {
		i++
	}
	from := max(0, i-40)
	return fmt.Sprintf("body differs at byte %d:\n  expected …%q\n  got      …%q", i, snippet(want, from), snippet(got, from))
}

func snippet(b []byte, from int) string {
	if from >= len(b) {
		return ""
	}
	return string(b[from:min(len(b), from+120)])
}

func strip(v any, drop map[string]bool) any {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			if drop[k] {
				delete(t, k)
			} else {
				t[k] = strip(x, drop)
			}
		}
	case []any:
		for i, x := range t {
			t[i] = strip(x, drop)
		}
	}
	return v
}

// jsonDiff returns the first difference as "path: expected X, got Y", or "".
func jsonDiff(path string, want, got any) string {
	switch w := want.(type) {
	case string:
		if w == redacted {
			return "" // record blanked this secret; any value matches
		}
	case json.Number:
		// Exact rational compare: 1 == 1.0, and 9007199254740993 != 9007199254740992.
		if g, ok := got.(json.Number); ok {
			wr, ok1 := new(big.Rat).SetString(w.String())
			gr, ok2 := new(big.Rat).SetString(g.String())
			if ok1 && ok2 && wr.Cmp(gr) == 0 {
				return ""
			}
		}
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			break
		}
		keys := make([]string, 0, len(w)+len(g))
		for k := range w {
			keys = append(keys, k)
		}
		for k := range g {
			if _, dup := w[k]; !dup {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			wv, inW := w[k]
			gv, inG := g[k]
			if !inG {
				return fmt.Sprintf("%s.%s: missing (expected %s)", path, k, jsonText(wv))
			}
			if !inW {
				return fmt.Sprintf("%s.%s: unexpected (got %s)", path, k, jsonText(gv))
			}
			if d := jsonDiff(path+"."+k, wv, gv); d != "" {
				return d
			}
		}
		return ""
	case []any:
		g, ok := got.([]any)
		if !ok {
			break
		}
		if len(w) != len(g) {
			return fmt.Sprintf("%s: expected %d items, got %d", path, len(w), len(g))
		}
		for i := range w {
			if d := jsonDiff(fmt.Sprintf("%s[%d]", path, i), w[i], g[i]); d != "" {
				return d
			}
		}
		return ""
	}
	if !reflect.DeepEqual(want, got) {
		return fmt.Sprintf("%s: expected %s, got %s", path, jsonText(want), jsonText(got))
	}
	return ""
}

func jsonText(v any) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false) // show <masked>, not \u003cmasked\u003e
	enc.Encode(v)
	b := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	if len(b) > 200 {
		return string(b[:200]) + "…"
	}
	return string(b)
}
