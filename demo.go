package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
)

// demo runs the whole loop against a tiny built-in app, so the first try needs no
// legacy app and no setup. Everything is on loopback and in a temporary folder.
func demo(out io.Writer) error {
	log.SetOutput(io.Discard) // the recorder's per-request log would drown the story
	defer log.SetOutput(os.Stderr)
	dir, err := os.MkdirTemp("", "go-anything-demo")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	legacyURL, stopLegacy, err := serve(demoLegacy())
	if err != nil {
		return err
	}
	defer stopLegacy()
	u, _ := url.Parse(legacyURL)
	recURL, stopRec, err := serve(newRecorder(u, dir, 0, false, nil))
	if err != nil {
		return err
	}
	fmt.Fprintln(out, paint(bold, "1. record")+"  A small bookshop app is running. These requests go to it through the recorder:")
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	cookie := ""
	for _, r := range [][3]string{{"GET", "/api/books", ""}, {"GET", "/api/books/1", ""}, {"GET", "/api/books/9", ""}, {"POST", "/login", "user=ann&password=demo"}, {"GET", "/account", ""}} {
		req, _ := http.NewRequest(r[0], recURL+r[1], strings.NewReader(r[2]))
		if r[2] != "" {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		resp, err := c.Do(req)
		if err != nil {
			stopRec()
			return err
		}
		resp.Body.Close()
		if set := resp.Cookies(); len(set) > 0 {
			cookie = set[0].Name + "=" + set[0].Value
		}
		fmt.Fprintf(out, "   %d  %s %s\n", resp.StatusCode, r[0], r[1])
	}
	stopRec() // waits, so every fixture is on disk
	fixtures, err := loadFixtures(dir)
	if err != nil {
		return err
	}

	for _, step := range []struct{ title, priceKey string }{
		{paint(bold, "2. port, with a mistake") + "  Go now answers /api/books/{id}, but it renamed a field. verify finds it:", "cost"},
		{paint(bold, "3. fix and verify again") + "  The Go route now answers like the original. The rest still runs on the old app:", "price"},
	} {
		front, stop, err := serve(demoFrontDoor(u, step.priceKey))
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "\n%s\n\n", step.title)
		_, err = runVerify(front, fixtures, defaultConfig, nil, secretFlag{"password": "demo"}, out)
		stop()
		if err != nil {
			return err
		}
	}
	fmt.Fprint(out, "\nThat is the loop. Now your app:\n\n  go-anything init --legacy http://localhost:8000\n")
	return nil
}

// serve starts h on a free loopback port. The returned stop waits for running requests.
func serve(h http.Handler) (string, func(), error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	srv := &http.Server{Handler: h} // #nosec G112 -- loopback, lives for the demo only
	go srv.Serve(ln)
	return "http://" + ln.Addr().String(), func() { srv.Shutdown(context.Background()) }, nil
}

func demoBook(w http.ResponseWriter, r *http.Request, priceKey string) {
	w.Header().Set("Content-Type", "application/json")
	if r.PathValue("id") != "1" {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":"no such book"}`)
		return
	}
	fmt.Fprintf(w, `{"id":1,"title":"The Go Programming Language",%q:39.99}`, priceKey)
}

func demoLegacy() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/books", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"count":1,"books":[{"id":1,"title":"The Go Programming Language"}]}`)
	})
	mux.HandleFunc("GET /api/books/{id}", func(w http.ResponseWriter, r *http.Request) { demoBook(w, r, "price") })
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("password") != "demo" {
			http.Error(w, "wrong password", http.StatusUnauthorized)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "ann", HttpOnly: true}) // #nosec G124 -- demo over loopback http
		http.Redirect(w, r, "/account", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /account", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("session"); err != nil || c.Value != "ann" {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		fmt.Fprint(w, "<h1>Hello ann</h1>")
	})
	return mux
}

// demoFrontDoor is what init generates, with one route ported.
func demoFrontDoor(legacy *url.URL, priceKey string) http.Handler {
	proxy := httputil.NewSingleHostReverseProxy(legacy)
	proxy.ModifyResponse = func(resp *http.Response) error {
		resp.Header.Set(servedBy, "legacy")
		return nil
	}
	mux := http.NewServeMux()
	mux.Handle("/", proxy)
	mux.HandleFunc("GET /api/books/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(servedBy, "go")
		demoBook(w, r, priceKey)
	})
	return mux
}
