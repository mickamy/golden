# golden

A lightweight snapshot testing toolkit for Go. It keeps your test expectations as JSON files that are easy to diff, review, and approve.

## Features

* Deterministic JSON encoding with stable key order
* Automatic snapshot file management under `.snapshot/`
* Simple approval workflow via flag or environment variable
* Minimal diff output for quick inspection
* Works out of the box with Go `testing`

## Installation

```bash
go get github.com/mickamy/golden
```

## Usage

```go
package example_test

import (
    "testing"
    
	"github.com/mickamy/golden"
)

type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

func TestExportUsers(t *testing.T) {
    got := []User{{ID: 1, Name: "Alice"}, {ID: 2, Name: "Bob"}}
    golden.Assert(t, got)
}
```

### Approving snapshots

When you first run:

```bash
go test ./... -v
```

A file is created under `.snapshot/TestExportUsers.json`.

If the test output changes, you can approve the new snapshot by:

```bash
go test ./... -args --golden.approve
# or
GOLDEN_APPROVE=1 go test ./...
```

### Custom snapshot name

```go
golden.Assert(t, got, golden.WithName("custom"))
```

Creates `.snapshot/custom.json`.

### Custom snapshot directory

Snapshots are written under `.snapshot/` by default. You can point them somewhere else with the flag supplied to `go test`:

```bash
go test ./... -args --golden.dir=testdata/snapshots
```

This stores snapshots under `testdata/snapshots/`.

## Philosophy

Golden files are useful for complex structured output tests. This package focuses on:

* Simple test API (`golden.Assert`)
* Deterministic serialization to avoid flaky diffs
* Explicit approval workflow for safe updates

## Requirements

* Go 1.21 or later

## License

[MIT](./LICENSE)
