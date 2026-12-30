package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha1"
	"embed"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type server struct {
	file string
	mu   sync.RWMutex // guards db and everything it holds
	db   *object
}

// request is what the handlers need from one HTTP request.
type request struct {
	method string
	url    string // absolute, for Link and Location
	query  query
	body   any
	header http.Header // response headers
}

// jsError is an exception json-server answers with a 500.
type jsError string

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Go-Anything", "go")
	h.Set("Vary", "Origin")
	h.Set("Access-Control-Allow-Credentials", "true")
	if o := r.Header.Get("Origin"); o != "" {
		h.Set("Access-Control-Allow-Origin", o)
	}
	if r.Method == http.MethodOptions {
		h.Set("Access-Control-Allow-Methods", "GET,HEAD,PUT,PATCH,POST,DELETE")
		h.Set("Vary", "Origin, Access-Control-Request-Headers")
		if a := r.Header.Get("Access-Control-Request-Headers"); a != "" {
			h.Set("Access-Control-Allow-Headers", a)
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	read := r.Method == http.MethodGet || r.Method == http.MethodHead
	if read && serveStatic(w, r) {
		return
	}
	h.Set("Cache-Control", "no-cache")
	h.Set("Pragma", "no-cache")
	h.Set("Expires", "-1")

	body, status, err := parseBody(w, r)
	if err != nil {
		h.Set("Content-Security-Policy", "default-src 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Vary", "Origin, Accept-Encoding")
		w.WriteHeader(status)
		fmt.Fprintf(w, "<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n<title>Error</title>\n</head>\n<body>\n<pre>%s</pre>\n</body>\n</html>\n", html.EscapeString(err.Error()))
		return
	}
	q := &request{method: r.Method, url: "http://" + r.Host + r.RequestURI, query: parseQuery(r.URL.RawQuery), body: body, header: h}
	if r.Method == http.MethodPost {
		h.Set("Vary", "Origin, X-HTTP-Method-Override")
		if m := r.Header.Get("X-HTTP-Method-Override"); m != "" {
			q.method = strings.ToUpper(m)
		}
	}
	if d, err := strconv.ParseFloat(first(q.query.take("_delay")), 64); err == nil && d > 0 {
		select {
		case <-time.After(time.Duration(min(d, 1<<31) * float64(time.Millisecond))):
		case <-r.Context().Done():
			return
		}
	}

	out, status := s.answer(q, strings.Split(strings.TrimPrefix(r.URL.EscapedPath(), "/"), "/"))
	defer buffers.Put(out)
	if status == http.StatusInternalServerError {
		h.Set("Content-Type", "text/html; charset=utf-8")
	} else {
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Type", "application/json; charset=utf-8")
		if cb := first(q.query.vals["callback"]); cb != "" {
			h.Set("Content-Type", "text/javascript; charset=utf-8")
			cb = notCallback.ReplaceAllString(cb, "")
			js := strings.NewReplacer("\u2028", `\u2028`, "\u2029", `\u2029`).Replace(out.String())
			out.Reset()
			fmt.Fprintf(out, "/**/ typeof %s === 'function' && %s(%s);", cb, cb, js)
		}
	}
	send(w, r, status, out.Bytes())
}

var notCallback = regexp.MustCompile(`[^\[\]\w$.]`)

var buffers = sync.Pool{New: func() any { return new(bytes.Buffer) }}

// answer runs the route and encodes its result while the data cannot change.
func (s *server) answer(q *request, path []string) (out *bytes.Buffer, status int) {
	out = buffers.Get().(*bytes.Buffer)
	out.Reset()
	if q.method == http.MethodGet || q.method == http.MethodHead {
		s.mu.RLock()
		defer s.mu.RUnlock()
	} else {
		s.mu.Lock()
		defer s.mu.Unlock()
	}
	defer func() {
		if e, ok := recover().(jsError); ok {
			out.Reset()
			out.WriteString(string(e))
			status = http.StatusInternalServerError
		}
	}()
	status, v := s.route(q, path)
	if v == nil {
		status, v = http.StatusNotFound, &object{}
	}
	out.Write(appendJSON(out.AvailableBuffer(), v, 0))
	return out, status
}

// send is Express's res.send: an ETag over the body, 304 when the client has it, gzip.
func send(w http.ResponseWriter, r *http.Request, status int, body []byte) {
	h := w.Header()
	h.Set("Vary", h.Get("Vary")+", Accept-Encoding")
	sum := sha1.Sum(body)
	etag := `W/"` + strconv.FormatInt(int64(len(body)), 16) + "-" + base64.StdEncoding.EncodeToString(sum[:])[:27] + `"`
	h.Set("ETag", etag)
	if status == http.StatusOK && (r.Method == http.MethodGet || r.Method == http.MethodHead) &&
		!strings.Contains(r.Header.Get("Cache-Control"), "no-cache") && matches(r.Header.Get("If-None-Match"), etag) {
		h.Del("Content-Type")
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if len(body) >= 1024 && r.Method != http.MethodHead && acceptsGzip(r.Header.Get("Accept-Encoding")) {
		h.Set("Content-Encoding", "gzip")
		w.WriteHeader(status)
		z := gzips.Get().(*gzip.Writer)
		defer gzips.Put(z)
		z.Reset(w)
		z.Write(body)
		z.Close()
		return
	}
	h.Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	w.Write(body)
}

var gzips = sync.Pool{New: func() any { return gzip.NewWriter(io.Discard) }}

func matches(header, etag string) bool {
	for tag := range strings.SplitSeq(header, ",") {
		if tag = strings.TrimSpace(tag); tag == "*" || strings.TrimPrefix(tag, "W/") == strings.TrimPrefix(etag, "W/") {
			return true
		}
	}
	return false
}

func acceptsGzip(header string) bool {
	for enc := range strings.SplitSeq(header, ",") {
		name, q, _ := strings.Cut(strings.ReplaceAll(enc, " ", ""), ";q=")
		if name == "gzip" || name == "*" {
			f, err := strconv.ParseFloat(q, 64)
			return q == "" || err == nil && f > 0
		}
	}
	return false
}

// parseBody reads a JSON or form body; any other body, or none, is an empty object.
func parseBody(w http.ResponseWriter, r *http.Request) (any, int, error) {
	ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	limit := int64(10 << 20)
	switch ct {
	case "application/json":
	case "application/x-www-form-urlencoded":
		limit = 100 << 10
	default:
		return &object{}, 0, nil
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	if tooBig := (*http.MaxBytesError)(nil); errors.As(err, &tooBig) {
		return nil, http.StatusRequestEntityTooLarge, errors.New("PayloadTooLargeError: request entity too large")
	}
	if err != nil {
		return nil, http.StatusBadRequest, errors.New("BadRequestError: request aborted")
	}
	if len(b) == 0 {
		return &object{}, 0, nil
	}
	if ct == "application/json" {
		v, err := parseJSON(b)
		switch v.(type) {
		case *object, []any:
			return v, 0, nil
		}
		if err == nil {
			err = errors.New("want an object or a list")
		}
		return nil, http.StatusBadRequest, fmt.Errorf("SyntaxError: %w", err)
	}
	o := &object{}
	for part := range strings.SplitSeq(string(b), "&") {
		k, v, _ := strings.Cut(part, "=")
		if part == "" {
			continue
		}
		k, v = unescape(k), unescape(v)
		switch old, _ := o.get(k); old := old.(type) {
		case nil:
			o.set(k, v)
		case []any:
			o.set(k, append(old, v))
		default:
			o.set(k, []any{old, v})
		}
	}
	return o, 0, nil
}

//go:embed public
var public embed.FS

// The files keep the date npm gives packages, so ETag and Last-Modified are stable.
var published = time.Date(1985, 10, 26, 8, 15, 0, 0, time.UTC)

var staticTypes = map[string]string{
	".html": "text/html; charset=UTF-8", ".js": "application/javascript; charset=UTF-8",
	".css": "text/css; charset=UTF-8", ".ico": "image/x-icon",
}

func serveStatic(w http.ResponseWriter, r *http.Request) bool {
	name, err := url.PathUnescape(strings.TrimPrefix(r.URL.EscapedPath(), "/"))
	if err != nil {
		return false
	}
	if name == "" {
		name = "index.html"
	}
	data, err := public.ReadFile("public/" + name)
	if err != nil {
		return false
	}
	h := w.Header()
	h.Set("Content-Type", staticTypes[path.Ext(name)])
	h.Set("Cache-Control", "public, max-age=0")
	h.Set("ETag", fmt.Sprintf(`W/"%x-%x"`, len(data), published.UnixMilli()))
	h.Set("Vary", "Origin, Accept-Encoding")
	http.ServeContent(w, r, name, published, bytes.NewReader(data))
	return true
}

// save writes the database after a change, as json-server does.
func (s *server) save() {
	if err := os.WriteFile(s.file, appendJSON(nil, s.db, 0), 0o644); err != nil {
		panic(jsError("Error: " + err.Error()))
	}
}
