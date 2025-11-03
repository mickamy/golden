package golden

import "strings"

// DiffSummary creates a short, human-readable context diff
// around the first line that differs between two strings.
//
// It is not a full LCS diff algorithm; instead, it finds the first
// mismatch and prints a small window of surrounding lines
// for quick inspection during test failures.
//
// Example output:
//
//	--- old
//	+++ new
//	  same line
//	- removed line
//	+ added line
//	  same line
func DiffSummary(a, b string, context int) string {
	// Split both inputs into lines and trim trailing newlines.
	al := strings.Split(strings.TrimRight(a, "\n"), "\n")
	bl := strings.Split(strings.TrimRight(b, "\n"), "\n")

	mx := max(len(al), len(bl))
	idx := -1

	// Find the first line index where they differ.
	for i := 0; i < mx; i++ {
		var s1, s2 string
		if i < len(al) {
			s1 = al[i]
		}
		if i < len(bl) {
			s2 = bl[i]
		}
		if s1 != s2 {
			idx = i
			break
		}
	}

	// No difference found.
	if idx == -1 {
		return "(no textual diff found)"
	}

	// Determine start and end of the context window.
	start := idx - context
	if start < 0 {
		start = 0
	}
	end := idx + context + 1
	if end < idx+1 {
		end = idx + 1
	}
	if end > mx {
		end = mx
	}

	// Build diff output lines.
	var out []string
	out = append(out, "--- old")
	out = append(out, "+++ new")

	for i := start; i < end; i++ {
		var s1, s2 string
		if i < len(al) {
			s1 = al[i]
		}
		if i < len(bl) {
			s2 = bl[i]
		}
		if s1 != s2 {
			if i < len(al) {
				out = append(out, "- "+s1)
			}
			if i < len(bl) {
				out = append(out, "+ "+s2)
			}
			continue
		}
		out = append(out, " "+s1)
	}

	return strings.Join(out, "\n")
}
