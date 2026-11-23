// Command go-anything records a legacy HTTP app's traffic, scaffolds a Go front
// door that proxies unported routes to it, and verifies the Go port against the
// recording.
package main

import (
	"errors"
	"fmt"
	"os"
)

const usage = `go-anything: move a legacy HTTP app to Go one route at a time.

  go-anything init   --legacy http://localhost:8000   scaffold a Go front door here
  go-anything record --target http://localhost:8000   proxy 127.0.0.1:9000 -> legacy, save fixtures
  go-anything verify --target http://localhost:8080   replay fixtures, exit 1 on any mismatch

Run any command with -h for its flags.`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "init":
		err = initCmd(os.Args[2:])
	case "record":
		err = record(os.Args[2:])
	case "verify":
		err = verify(os.Args[2:], os.Stdout)
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if errors.Is(err, errParity) {
		os.Exit(1) // verify already printed the diffs
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "go-anything:", err)
		os.Exit(1)
	}
}
