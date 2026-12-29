package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

func record(args []string) error {
	fs := flag.NewFlagSet("record", flag.ExitOnError)
	target := fs.String("target", "", "legacy app URL, e.g. http://localhost:8000")
	listen := fs.String("listen", "127.0.0.1:9000", "address the recording proxy listens on (use :9000 to accept other machines)")
	dir := fs.String("dir", defaultDir, "where fixtures are written")
	keepSecrets := fs.Bool("keep-secrets", false, "write Authorization, Cookie and similar headers to fixtures as-is")
	skip := fs.String("skip", "", `proxy but do not save paths matching this regex, e.g. '\.(css|js|png|ico)$'`)
	fs.Parse(args)

	var skipRE *regexp.Regexp
	if *skip != "" {
		re, err := regexp.Compile(*skip)
		if err != nil {
			return fmt.Errorf("--skip: %w", err)
		}
		skipRE = re
	}
	u, err := parseTarget(*target)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*dir, 0o700); err != nil {
		return err
	}
	start, err := lastSeq(*dir)
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		return err
	}
	log.SetFlags(log.Ltime)
	log.Printf("recording %s into %s", u, *dir)
	log.Printf("open http://%s and use your app as normal; Ctrl-C when done", browserAddr(ln.Addr()))
	if err := reachable(u); err != nil {
		log.Printf("warning: %v", err)
	}
	srv := &http.Server{Handler: newRecorder(u, *dir, start, *keepSecrets, skipRE), ReadHeaderTimeout: 10 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	// Let requests in flight finish so their fixtures are complete.
	grace, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	srv.Shutdown(grace)
	fixtures, err := loadFixtures(*dir)
	if err != nil {
		return err
	}
	routes := map[string]bool{}
	for _, f := range fixtures {
		routes[f.Method+" "+routeName(f.Path)] = true
	}
	log.Printf("%d requests on %d routes in %s", len(fixtures), len(routes), *dir)
	if len(fixtures) > 0 {
		log.Printf("next: reset the app's data, then go-anything verify --target %s", u)
	}
	return nil
}

// browserAddr turns a listen address such as [::]:9000 into one a browser can open.
func browserAddr(a net.Addr) string {
	host, port, _ := net.SplitHostPort(a.String())
	if ip := net.ParseIP(host); ip != nil && ip.IsUnspecified() {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}

// reachable dials u, so a server that is not running is reported once and plainly.
func reachable(u *url.URL) error {
	port := u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
	}
	c, err := net.DialTimeout("tcp", net.JoinHostPort(u.Hostname(), port), 5*time.Second)
	if err != nil {
		return fmt.Errorf("nothing answers at %s. Is it running? (%v)", u, err)
	}
	return c.Close()
}

func parseTarget(s string) (*url.URL, error) {
	u, err := url.Parse(s)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("need a URL like http://localhost:8000, got %q", s)
	}
	return u, nil
}

// newRecorder proxies every request to target and saves it as a fixture, except paths
// matching skip (nil saves everything).
func newRecorder(target *url.URL, dir string, start int64, keepSecrets bool, skip *regexp.Regexp) http.Handler {
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		w.(*capture).proxyErr = err
		http.Error(w, "go-anything: legacy app unreachable: "+err.Error(), http.StatusBadGateway)
	}
	proxy.ModifyResponse = func(resp *http.Response) error {
		// An absolute redirect to the legacy app, or a cookie bound to its domain, would
		// take the browser around the recorder.
		if loc := resp.Header.Get("Location"); loc != "" {
			resp.Header.Set("Location", relLocation(loc, target.Host))
		}
		for i, c := range resp.Header["Set-Cookie"] {
			resp.Header["Set-Cookie"][i] = cookieDomain.ReplaceAllString(c, "")
		}
		return nil
	}
	var warnLinks sync.Once
	var seq atomic.Int64
	seq.Store(start)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.Header.Del("Accept-Encoding") // uncompressed responses keep fixtures readable
		// The legacy app sees its own host, not the recorder's, so bodies that echo the
		// Host header (error pages, absolute links) replay identically.
		clientHost := r.Host
		r.Host = target.Host
		// CSRF checks compare Origin and Referer with that host.
		for _, h := range []string{"Origin", "Referer"} {
			if v, err := url.Parse(r.Header.Get(h)); err == nil && v.Host == clientHost {
				v.Scheme, v.Host = target.Scheme, target.Host
				r.Header.Set(h, v.String())
			}
		}
		// A browser revalidating its cache would record an empty 304 instead of the page.
		r.Header.Del("If-None-Match")
		r.Header.Del("If-Modified-Since")

		w.Header()["Content-Type"] = nil // forward the legacy response as-is: no sniffed Content-Type
		c := &capture{ResponseWriter: w}
		began := time.Now()
		proxy.ServeHTTP(c, r)
		if c.proxyErr != nil {
			log.Printf("not recorded: %q %q: %v", r.Method, r.URL.String(), c.proxyErr) // #nosec G706 -- request values are %q-escaped
			return
		}
		if c.status() == http.StatusSwitchingProtocols {
			log.Printf("not recorded: %q is a WebSocket; it is proxied but cannot be replayed", r.URL.Path) // #nosec G706 -- %q-escaped
			return
		}
		if skip != nil && skip.MatchString(r.URL.Path) {
			return
		}
		if strings.Contains(w.Header().Get("Content-Type"), "html") && bytes.Contains(c.body.Bytes(), []byte(target.Scheme+"://"+target.Host)) {
			warnLinks.Do(func() {
				log.Printf("warning: pages link to %s directly, and clicks on those links are not recorded. Set the app's own base URL to http://%s while recording", target, clientHost)
			})
		}
		reqHeaders, respHeaders := r.Header.Clone(), w.Header().Clone()
		reqBody, respBody := body, c.body.Bytes()
		if !keepSecrets {
			redact(reqHeaders)
			redact(respHeaders)
			reqBody = redactBody(reqBody, r.Header.Get("Content-Type"))
			respBody = redactBody(respBody, respHeaders.Get("Content-Type"))
		}
		if loc := respHeaders.Get("Location"); loc != "" {
			respHeaders.Set("Location", relLocation(loc, target.Host, clientHost))
		}
		// Numbered on completion, so replay order follows the order state changed.
		n := seq.Add(1)
		f := Fixture{
			ID:        fixtureName(n, r.Method, r.URL.Path),
			Method:    r.Method,
			Path:      r.URL.RequestURI(),
			Host:      target.Host,
			Headers:   reqHeaders,
			Body:      reqBody,
			Expected:  Response{Status: c.status(), Headers: respHeaders, Body: respBody},
			LatencyMS: time.Since(began).Milliseconds(),
		}
		if err := writeFixture(dir, f); err != nil {
			log.Printf("record: %v", err)
			return
		}
		log.Printf("%06d  %d  %s %q", n, f.Expected.Status, f.Method, f.Path) // #nosec G706 -- method is a token, path %q-escaped
	})
}

var cookieDomain = regexp.MustCompile(`(?i);\s*domain=[^;]*`)

// capture tees the response to the client and to a buffer.
type capture struct {
	http.ResponseWriter
	code     int
	body     bytes.Buffer
	proxyErr error
}

func (c *capture) WriteHeader(code int) {
	// 1xx (e.g. 103 Early Hints) precedes the real status; 101 is final.
	if c.code == 0 && (code >= 200 || code == http.StatusSwitchingProtocols) {
		c.code = code
	}
	c.ResponseWriter.WriteHeader(code)
}

func (c *capture) Write(p []byte) (int, error) {
	if c.code == 0 {
		c.code = http.StatusOK
	}
	c.body.Write(p)
	return c.ResponseWriter.Write(p)
}

// Unwrap lets ReverseProxy reach the real writer's Flush for streamed responses.
func (c *capture) Unwrap() http.ResponseWriter { return c.ResponseWriter }

func (c *capture) status() int {
	if c.code == 0 {
		return http.StatusOK
	}
	return c.code
}
