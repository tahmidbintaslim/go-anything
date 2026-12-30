// Command go-anything records a legacy HTTP app's traffic, scaffolds a Go front
// door that proxies unported routes to it, and verifies the Go port against the
// recording.
package main

import (
	"errors"
	"fmt"
	"os"
	"runtime/debug"
)

const usage = `go-anything: move a legacy HTTP app to Go one route at a time.

  go-anything demo                                    see the whole loop in a few seconds, no setup
  go-anything init   --legacy http://localhost:8000   scaffold a Go front door here
  go-anything record --target http://localhost:8000   proxy 127.0.0.1:9000 -> legacy, save fixtures
  go-anything verify --target http://localhost:8080   replay fixtures, exit 1 on any mismatch
  go-anything version

Run any command with -h for its flags. Docs: https://go-anything.tahmid.space/reference.html`

// version is set by release builds; go install builds read it from the module.
var version = ""

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	useColor = isTerminal(os.Stdout) && os.Getenv("NO_COLOR") == ""
	var err error
	switch os.Args[1] {
	case "demo":
		err = demo(os.Stdout)
	case "init":
		err = initCmd(os.Args[2:])
	case "record":
		err = record(os.Args[2:])
	case "verify":
		err = verify(os.Args[2:], os.Stdout)
	case "version", "--version", "-v":
		fmt.Println("go-anything", versionString())
	case "help", "--help", "-h":
		fmt.Println(usage)
	default:
		fmt.Fprintf(os.Stderr, "go-anything: unknown command %q\n\n%s\n", os.Args[1], usage)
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

func versionString() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" {
		return bi.Main.Version
	}
	return "(devel)"
}

// ANSI codes, used only when stdout is a terminal.
const (
	bold, red, green, amber, cyan = "1", "31", "32", "33", "36"
)

var useColor bool

func paint(code, s string) string {
	if !useColor {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
