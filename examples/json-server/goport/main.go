// json-server 0.17.4 in Go: a REST API over one JSON file. Same routes, same answers,
// byte for byte, for everything in ../requests.txt; see ../README.md for what is left out.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

func main() {
	host := flag.String("host", "localhost", "address to listen on")
	port := flag.String("port", "3000", "port to listen on")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: json-server-go [--host localhost] [--port 3000] db.json")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	s, err := open(flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	addr := net.JoinHostPort(*host, *port)
	srv := &http.Server{Addr: addr, Handler: s, ReadHeaderTimeout: 10 * time.Second}
	log.Printf("serving %s on http://%s", flag.Arg(0), addr)
	log.Fatal(srv.ListenAndServe())
}

// open reads a database: one JSON object whose values are lists or objects.
func open(file string) (*server, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	v, err := parseJSON(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	db, ok := v.(*object)
	if !ok {
		return nil, errors.New(file + ": want a JSON object")
	}
	for i, k := range db.keys {
		switch db.vals[i].(type) {
		case []any, *object:
		default:
			if k != "$schema" {
				return nil, fmt.Errorf("%s: %q must be a list or an object", file, k)
			}
		}
	}
	return &server{file: file, db: db}, nil
}
