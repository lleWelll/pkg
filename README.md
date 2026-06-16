# pkg

`pkg` is a small Go command-line tool for finding modules in your local Go module cache.

It scans `$HOME/go/pkg/mod`, matches cached module names by a search term, normalizes Go's escaped module path casing, removes duplicate versions, and prints matching module import paths in sorted order.

## Why Use pkg?

- Quickly find Go modules already downloaded on your machine.
- Search by partial package name instead of remembering a full module path.
- Collapse multiple cached versions into one readable module path.
- Decode Go module cache escape sequences such as `!sirupsen` back to `Sirupsen`.
- Use a dependency-free CLI implemented with the Go standard library.

## Requirements

- Go 1.24.4 or newer, matching the version declared in `go.mod`.
- A populated Go module cache at `$HOME/go/pkg/mod`.

If your module cache is empty, run `go mod download` inside a Go project first.

## Installation

Install directly from the module:

```sh
go install github.com/lleWelll/pkg@latest
```

Make sure your Go binary directory is on your `PATH`:

```sh
export PATH="$(go env GOPATH)/bin:$PATH"
```

## Usage

Search for cached modules by name:

```sh
pkg chi
```

Example output:

```text
github.com/go-chi/chi
```

Searches are case-insensitive and match partial module names:

```sh
pkg json
```

Show the installed version:

```sh
pkg --version
```

If no cached module matches the search term, `pkg` prints:

```text
no modules found
```

## How It Works

`pkg` walks the local Go module cache under:

```text
$HOME/go/pkg/mod
```

Go stores downloaded modules in versioned directories such as:

```text
github.com/example/project@v1.2.3
```

The command detects those versioned directories, strips the version suffix, de-duplicates matches across versions, sorts the results, and prints module paths.

