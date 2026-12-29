package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed templates/*
var templates embed.FS

func initCmd(args []string) error {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	legacy := fs.String("legacy", "", "URL of the running legacy app, e.g. http://localhost:8000")
	module := fs.String("module", "app", "Go module path for the generated project")
	out := fs.String("out", ".", "directory to create the project in")
	fs.Parse(args)

	if _, err := parseTarget(*legacy); err != nil {
		return err
	}
	tmpl := func(name string) string {
		b, err := templates.ReadFile("templates/" + name)
		if err != nil {
			panic(err) // embedded at build time; missing means a broken build
		}
		return strings.ReplaceAll(string(b), "{{LEGACY_URL}}", *legacy)
	}
	cfg, _ := json.MarshalIndent(defaultConfig, "", "  ")
	agents := tmpl("AGENTS.md")
	files := map[string]string{
		"go.mod":                   "module " + *module + "\n\ngo 1.22\n", // 1.22+ for method patterns in ServeMux
		"main.go":                  tmpl("main.go.tmpl"),
		"routes.go":                tmpl("routes.go.tmpl"),
		"CLAUDE.md":                agents,
		"AGENTS.md":                agents,
		".cursorrules":             agents,
		".go-anything/config.json": string(cfg) + "\n",
	}

	// Check everything first so a refusal leaves no half-written project.
	for name := range files {
		if exists(filepath.Join(*out, name)) {
			return fmt.Errorf("%s already exists; init never overwrites files", filepath.Join(*out, name))
		}
	}
	for name, body := range files {
		p := filepath.Join(*out, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			return err
		}
	}
	// Optional: an existing .gitignore is left alone rather than blocking init.
	if gi := filepath.Join(*out, ".gitignore"); !exists(gi) {
		if err := os.WriteFile(gi, []byte("/app\n*.log\n"), 0o644); err != nil {
			return err
		}
	}
	fmt.Printf(`Created a Go front door in %s
Next:
  1. go-anything record --target %s     then use your app at http://127.0.0.1:9000
  2. go-anything verify --target %s     the recording must pass against the legacy app itself
  3. ask your agent to port one route; CLAUDE.md / AGENTS.md hold the loop
`, *out, *legacy, *legacy)
	return nil
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
