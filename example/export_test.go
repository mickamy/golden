package example

import (
	"testing"

	"github.com/mickamy/golden"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func ExportUsers() []User {
	return []User{{ID: 1, Name: "Alice"}, {ID: 2, Name: "Bob"}}
}

func TestExportUsers(t *testing.T) {
	golden.Assert(t, ExportUsers())
}
