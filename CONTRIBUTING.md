# Contributing to go-anything

Thanks for helping. Bug reports, fixes, and write-ups of real ports are all welcome, and you don't
need to ask before opening a pull request for a bug fix.

## Before you start

- **A bug:** open an [issue](https://github.com/tahmidbintaslim/go-anything/issues/new/choose) with the command you ran, its output, your
  platform and the go-anything version. A tiny legacy app that shows it helps most.
- **A bigger change** (a new command, a change to the fixture format or to what `verify`
  compares): open an issue first so we can agree on the shape before you write it.
- **A security problem:** don't open a public issue; see [SECURITY.md](./SECURITY.md).

## Set up

You need Go 1.22 or newer (`go.mod` pins the toolchain CI uses; with [mise](https://mise.jdx.dev),
`mise use go@1.27.4`). Standard library only, so there is nothing else to install.

```sh
git clone https://github.com/tahmidbintaslim/go-anything
cd go-anything
go vet ./...
go test -race ./...
```

The examples need their legacy runtimes: Node 22 for `examples/todos` and Ruby 3.3 for
`examples/notes-ruby`. Each example's README says how to record and verify it.

## Make the change

- **Every fix comes with a test that fails without it.** Run the test against the old code once to
  be sure it does. Tests live in `main_test.go` and spin up real HTTP servers with `httptest`.
- **No new dependencies.** go-anything is one static binary built from the standard library.
- **Fixtures are a contract.** A change to the fixture JSON must keep reading old fixtures.
- Run `gofmt`, `go vet ./...` and `go test -race ./...` before you push. CI also runs
  `govulncheck`.
- Update the README, `docs/reference.html` and `CHANGELOG.md` when users will notice the change.

## Pull requests

Fill in the template: what changed and why, what you ran to check it, and what you couldn't check.
Small pull requests get reviewed faster. Your contribution is licensed under MIT, like the rest of
the project.
