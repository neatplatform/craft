# AGENTS.md

Guidance for AI coding agents working in this repository.

## Purpose

Craft is a lightweight toolkit for building **minimal**, **elegant** command-line applications in Go.
It packages up the code every small CLI app ends up writing again:
reading flags, prompting for input, printing styled output, and running shell commands.

The core design principles:

  - **Small and focused**: each package solves one problem.
  - **Independent**: packages can be imported on their own. Do not add dependencies between public packages.
  - **Declarative**: prefer struct tags and plain Go values over builders and frameworks.
  - **Testable**: APIs should be easy to fake in the consumer's tests (e.g., `ui.NewNop`, `shell.RunnerFunc`).
  - **Easy to use, hard to misuse**: keep public APIs minimal and stable, with sensible defaults.

## Repository Structure

This is a **library** repository. There is no `main` application.
It is a single Go module (`go.mod` at the root) with one top-level directory per package:

Each package usually has:

  - `README.md`: an overview and a *Quick Start* with runnable snippets.
  - `<package>.go`: holds the package doc comment (`// Package <name> ...`) and the main API.
  - `*_test.go`: unit tests next to the code they test.
  - `example_test.go`: `Example*` functions, which show up on pkg.go.dev.

Platform-specific code uses build-tagged files (e.g., `askit/term_{unix,linux,bsd,windows,other}.go`).
When you change one, keep the others in sync so the package builds on every platform.

## Development

Before finishing a change, make sure the code is formatted and all checks pass:

```bash
gofmt -l .  # should print nothing
go vet ./...
go test -race ./...
```

For changes to platform-specific code, also check cross-compilation (e.g., `GOOS=windows go build ./...`).

## Coding Conventions

  - **Standard Go style.** Every exported identifier has a doc comment. Use `[Identifier]` doc links where they help.
  - **Struct tag behavior is documented.** The package doc comments of `askit` and `flagit` describe the tag format,
    supported types, and nested struct handling. Keep them accurate when you change that behavior.
  - **Keep `internal/` internal.** Code that is not part of the public API goes under `internal/`.
    Reflection logic shared by `askit` and `flagit` belongs in `internal/rflct`, not duplicated in each package.
  - **Dependencies.** The module depends only on the standard library (plus `testify` for tests).
    Do not add third-party modules. Keep compatibility with the Go version in `go.mod`.
  - **Avoid Windows-reserved names.** Do not use `aux`, `con`, `nul`, `prn`, `com1–com9`, or `lpt1–lpt9` as a file or directory name,
    regardless of case or extension (e.g., `aux.go`, `AUX.md`, `con.txt`).
    Windows reserves these names, and Go's module tooling (`golang.org/x/mod/module.CheckFilePath`) rejects them on all platforms,
    preventing the module from being downloaded or imported.

## Testing Conventions

  - Use `github.com/stretchr/testify/assert` for assertions.
  - Prefer **table-driven tests** (`tests := []struct{ name string; ... }{...}` with `t.Run(tc.name, ...)`).
  - Do not depend on a real terminal or stdin in tests. Inject readers, writers, and runners instead.

## Documentation

When you add, remove, or rename a package, or change its public behavior, update:

  1. The package doc comment and its `README.md`.
  2. The `Example*` functions in `example_test.go`.
  3. The top-level `README.md`, if the summary of what Craft offers or the Quick Start changes.
