package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

// golden CLI provides a thin wrapper around `go test` for a consistent approval UX.
func main() {
	if len(os.Args) < 2 {
		usage()
		return
	}
	sub := os.Args[1]
	switch sub {
	case "test":
		// Run `go test ./...` (no approval)
		cmd := exec.Command("go", append([]string{"test", "./..."}, os.Args[2:]...)...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			os.Exit(exitCode(err))
		}
	case "approve":
		// Run tests with approval environment variable enabled
		cmd := exec.Command("go", append([]string{"test", "./...", "-v"}, os.Args[2:]...)...)
		cmd.Env = append(os.Environ(), "GOLDEN_APPROVE=1")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			os.Exit(exitCode(err))
		}
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Println("golden — snapshot testing helper for Go")
	fmt.Println("usage:")
	fmt.Println(" golden test # run go test ./...")
	fmt.Println(" golden approve [args] # run go test ./... with GOLDEN_APPROVE=1")
	fmt.Println("notes:")
	fmt.Println(" inside tests: use snapshot.Assert(t, value)")
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return 1
}
