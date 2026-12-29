package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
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
	ported := fs.Bool("ported", false, "also fail if the legacy app, not Go, answered any replayed request")
	secrets := secretFlag{}
	fs.Var(secrets, "secret", `value for a REDACTED request body field, e.g. --secret password=test-pass (repeatable)`)
	fs.Parse(args)

	u, err := parseTarget(*target)
	if err != nil {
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
		fixtures = selectRoute(fixtures, *only)
	}
	if len(fixtures) == 0 {
		if *only != "" {
			return fmt.Errorf("no fixtures in %s matching %q; --only takes a path such as /api/todos", *dir, *only)
		}
		return fmt.Errorf("no fixtures in %s (run go-anything record first)", *dir)
	}
	if err := reachable(u); err != nil {
		return err
	}
	res, err := runVerify(strings.TrimRight(*target, "/"), fixtures, cfg, extra, secrets, out)
	if err != nil {
		return err
	}
	if *ported {
		switch {
		case res.legacy > 0:
			fmt.Fprintf(out, "FAIL --ported: %d fixtures were answered by the legacy app, not by Go\n", res.legacy)
			return errParity
		case res.goServed == 0:
			return fmt.Errorf("--ported needs a front door that says who answered (the X-Go-Anything header in main.go, written by init since v0.2.0)")
		}
	}
	if res.failed > 0 {
		return errParity
	}
	return nil
}

// selectRoute keeps the fixtures of one route. Earlier requests that sign in are kept
// too, marked setup: replayed for their cookies and tokens but not compared.
func selectRoute(all []Fixture, route string) []Fixture {
	last, needsLogin := -1, false
	for i, f := range all {
		if matchRoute(f.Path, route) {
			last = i
			needsLogin = needsLogin || f.Headers.Get("Cookie") != "" || f.Headers.Get("Authorization") != ""
		}
	}
	var kept []Fixture
	for _, f := range all[:last+1] {
		if !matchRoute(f.Path, route) {
			if !needsLogin || !signsIn(f) {
				continue
			}
			f.setup = true
		}
		kept = append(kept, f)
	}
	return kept
}

// result counts compared fixtures. goServed and legacy stay 0 when the target does not
// say who answered, as when it is the legacy app itself.
type result struct{ failed, goServed, legacy int }

// servedBy is the header the generated front door sets to "go" or "legacy".
const servedBy = "X-Go-Anything"

// runVerify replays fixtures in recorded order and reports every mismatch, not just
// the first, so an agent sees the whole picture in one run.
func runVerify(target string, fixtures []Fixture, cfg Config, extra http.Header, secrets secretFlag, out io.Writer) (result, error) {
	var res result
	masks := make([]*regexp.Regexp, 0, len(cfg.Masks))
	for _, m := range cfg.Masks {
		re, err := regexp.Compile(m)
		if err != nil {
			return res, fmt.Errorf("mask %q: %w", m, err)
		}
		masks = append(masks, re)
	}
	client := &http.Client{
		Timeout: 30 * time.Second,
		// Recorded 3xx responses are compared as-is, not followed.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	type route struct {
		name          string
		passed, total int
		by            map[string]bool
	}
	var routes []*route
	byName := map[string]*route{}
	hints := map[string]bool{}
	setup := 0
	sess := newSession(secrets)
	for _, f := range fixtures {
		f.Body = sess.fill(f.Body, f.Headers.Get("Content-Type"))
		got, err := replay(client, target, f, extra, sess)
		if err == nil {
			sess.learn(got)
		}
		if f.setup {
			setup++
			continue
		}
		name := fmt.Sprintf("%-6s %s", f.Method, routeName(f.Path))
		r := byName[name]
		if r == nil {
			r = &route{name: name, by: map[string]bool{}}
			byName[name] = r
			routes = append(routes, r)
		}
		r.total++
		switch by := got.Headers.Get(servedBy); by {
		case "go":
			res.goServed++
			r.by["Go"] = true
		case "legacy":
			res.legacy++
			r.by["legacy"] = true
		}
		var diff string
		if err != nil {
			diff = "request failed: " + err.Error()
		} else {
			diff = compare(f.Expected, got, cfg, masks)
		}
		if diff == "" {
			r.passed++
			continue
		}
		res.failed++
		fmt.Fprintf(out, "%s %s %s  (%s)\n  %s\n", paint(red, "FAIL"), f.Method, f.Path, f.ID, strings.ReplaceAll(diff, "\n", "\n  "))
		if f.Headers.Get("Authorization") == redacted && extra.Get("Authorization") == "" && len(sess.tokens) == 0 {
			hints[`some requests were recorded with an Authorization header, which is REDACTED. Pass a test one: -H "Authorization: Bearer <token>"`] = true
		}
		rewriteFields(f.Body, f.Headers.Get("Content-Type"), func(k string, v any) (any, bool) {
			if v == redacted {
				hints[fmt.Sprintf("the recorded %q is REDACTED. Pass a test value: --secret %s=<value>", k, k)] = true
			}
			return nil, false
		})
	}

	if res.failed > 0 {
		fmt.Fprintln(out)
	}
	width, goRoutes := 0, 0
	for _, r := range routes {
		width = max(width, len(r.name))
	}
	for _, r := range routes {
		mark := paint(green, "ok  ")
		if r.passed < r.total {
			mark = paint(red, "FAIL")
		}
		by := ""
		switch {
		case r.by["Go"] && r.by["legacy"]:
			by = paint(amber, "Go + legacy")
		case r.by["Go"]:
			by = paint(cyan, "Go")
			goRoutes++
		case r.by["legacy"]:
			by = paint(amber, "legacy")
		}
		fmt.Fprintln(out, strings.TrimRight(fmt.Sprintf("%s  %-*s  %3d/%-3d  %s", mark, width, r.name, r.passed, r.total, by), " "))
	}
	fmt.Fprintln(out)
	if setup > 0 {
		fmt.Fprintf(out, "also replayed %d earlier requests to sign in, not compared\n", setup)
	}
	total := len(fixtures) - setup
	fmt.Fprintf(out, "%d/%d fixtures matched\n", total-res.failed, total)
	if res.goServed+res.legacy > 0 {
		fmt.Fprintf(out, "%d of %d routes answered by Go\n", goRoutes, len(routes))
	}
	for _, h := range slices.Sorted(maps.Keys(hints)) {
		fmt.Fprintln(out, "hint:", h)
	}
	return res, nil
}

var skipReqHeaders = map[string]bool{"Host": true, "Content-Length": true, "Connection": true, "Accept-Encoding": true}

func replay(c *http.Client, target string, f Fixture, extra http.Header, sess *session) (Response, error) {
	req, err := http.NewRequest(f.Method, target+f.Path, bytes.NewReader(f.Body))
	if err != nil {
		return Response{}, err
	}
	for k, vs := range f.Headers {
		if !skipReqHeaders[http.CanonicalHeaderKey(k)] && vs[0] != redacted {
			req.Header[k] = vs
		}
	}
	sess.apply(req, f.Headers)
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

// maxDiffs keeps one badly broken list from burying every other failure.
const maxDiffs = 10

func compareBodies(want, got []byte, ignore []string, masks []*regexp.Regexp) string {
	for _, re := range masks {
		want = re.ReplaceAll(want, []byte("<masked>"))
		got = re.ReplaceAll(got, []byte("<masked>"))
	}
	want, got = maskCSRF(want), maskCSRF(got)
	wj, werr := decodeJSON(want)
	gj, gerr := decodeJSON(got)
	if werr == nil && gerr == nil {
		drop := map[string]bool{}
		for _, k := range ignore {
			drop[k] = true
		}
		diffs := jsonDiff("body", strip(wj, drop), strip(gj, drop))
		if extra := len(diffs) - maxDiffs; extra > 0 {
			diffs = append(diffs[:maxDiffs], fmt.Sprintf("… and %d more differences", extra))
		}
		return strings.Join(diffs, "\n")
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

// jsonDiff returns every difference as "path: expected X, got Y".
func jsonDiff(path string, want, got any) []string {
	switch w := want.(type) {
	case string:
		if w == redacted {
			return nil // record blanked this secret; any value matches
		}
	case json.Number:
		// Exact rational compare: 1 == 1.0, and 9007199254740993 != 9007199254740992.
		if g, ok := got.(json.Number); ok {
			wr, ok1 := new(big.Rat).SetString(w.String())
			gr, ok2 := new(big.Rat).SetString(g.String())
			if ok1 && ok2 && wr.Cmp(gr) == 0 {
				return nil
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
		var diffs []string
		for _, k := range keys {
			wv, inW := w[k]
			gv, inG := g[k]
			switch {
			case !inG:
				diffs = append(diffs, fmt.Sprintf("%s.%s: missing (expected %s)", path, k, jsonText(wv)))
			case !inW:
				diffs = append(diffs, fmt.Sprintf("%s.%s: unexpected (got %s)", path, k, jsonText(gv)))
			default:
				diffs = append(diffs, jsonDiff(path+"."+k, wv, gv)...)
			}
		}
		return diffs
	case []any:
		g, ok := got.([]any)
		if !ok {
			break
		}
		if len(w) != len(g) {
			return []string{fmt.Sprintf("%s: expected %d items, got %d", path, len(w), len(g))}
		}
		var diffs []string
		for i := range w {
			diffs = append(diffs, jsonDiff(fmt.Sprintf("%s[%d]", path, i), w[i], g[i])...)
		}
		return diffs
	}
	if !reflect.DeepEqual(want, got) {
		return []string{fmt.Sprintf("%s: expected %s, got %s", path, jsonText(want), jsonText(got))}
	}
	return nil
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
