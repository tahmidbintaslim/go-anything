package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"sync/atomic"
	"time"
)

func record(args []string) error {
	fs := flag.NewFlagSet("record", flag.ExitOnError)
	target := fs.String("target", "", "legacy app URL, e.g. http://localhost:8000")
	listen := fs.String("listen", "127.0.0.1:9000", "address the recording proxy listens on (use :9000 to accept other machines)")
	dir := fs.String("dir", defaultDir, "where fixtures are written")
	keepSecrets := fs.Bool("keep-secrets", false, "write Authorization, Cookie and similar headers to fixtures as-is")
	fs.Parse(args)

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
	log.Printf("recording: send traffic to %s, it is proxied to %s and saved in %s", *listen, u, *dir)
	srv := &http.Server{Handler: newRecorder(u, *dir, start, *keepSecrets), ReadHeaderTimeout: 10 * time.Second}
	return srv.Serve(ln)
}

func parseTarget(s string) (*url.URL, error) {
	u, err := url.Parse(s)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("need a URL like http://localhost:8000, got %q", s)
	}
	return u, nil
}

// newRecorder proxies every request to target and saves it as a fixture.
func newRecorder(target *url.URL, dir string, start int64, keepSecrets bool) http.Handler {
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		w.(*capture).proxyErr = err
		http.Error(w, "go-anything: legacy app unreachable: "+err.Error(), http.StatusBadGateway)
	}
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

		w.Header()["Content-Type"] = nil // forward the legacy response as-is: no sniffed Content-Type
		c := &capture{ResponseWriter: w}
		began := time.Now()
		proxy.ServeHTTP(c, r)
		if c.proxyErr != nil {
			log.Printf("not recorded: %q %q: %v", r.Method, r.URL.String(), c.proxyErr) // #nosec G706 -- request values are %q-escaped
			return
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
		}
	})
}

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
