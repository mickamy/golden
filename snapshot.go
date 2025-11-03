package golden

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var (
	// approveFlag controls whether to update snapshots on mismatch.
	// Can be set via CLI flag (-args --golden.approve) or env var GOLDEN_APPROVE=1.
	approveFlag = flag.Bool("golden.approve", false, "approve snapshot updates (go test -args --golden.approve). Alternatively set GOLDEN_APPROVE=1")

	// rootDirFlag defines the root directory where snapshot JSON files are stored.
	rootDirFlag = flag.String("golden.dir", ".snapshot", "directory to store snapshot files")
)

// Option represents an optional configuration for Assert.
type Option func(*config)

// config holds optional parameters for snapshot behavior.
type config struct {
	name string // optional override for snapshot name; defaults to t.Name()
}

// WithName overrides the default snapshot name derived from t.Name().
func WithName(n string) Option { return func(c *config) { c.name = n } }

// isApprove checks if approval mode is active, via env var or flag.
func isApprove() bool {
	if v := os.Getenv("GOLDEN_APPROVE"); v == "1" || strings.EqualFold(v, "true") {
		return true
	}
	return *approveFlag
}

// Assert serializes the given value into canonical JSON and compares it
// with the stored snapshot. If the snapshot doesn't exist, it is created.
// If it differs, the test fails unless approval mode is enabled.
//
// Behavior summary:
//   - First run: create a new snapshot under .snapshot/
//   - Subsequent runs: compare current output with stored JSON
//   - With GOLDEN_APPROVE=1 or --golden.approve: overwrite snapshot on change
//
// Example:
//
//	func TestExample(t *testing.T) {
//	    golden.Assert(t, result)
//	}
func Assert(t *testing.T, v any, opts ...Option) {
	t.Helper()

	// Apply optional configurations.
	cfg := &config{}
	for _, opt := range opts {
		opt(cfg)
	}
	name := strings.TrimSpace(cfg.name)
	if name == "" {
		name = t.Name() // Default to the current test's name.
	}

	// Encode into deterministic JSON.
	b, err := CanonicalJSON(v)
	if err != nil {
		t.Fatalf("snapshot: encode error: %v", err)
	}
	b = append(b, '\n') // Ensure trailing newline for readability.

	// Ensure snapshot root directory exists.
	if err := os.MkdirAll(*rootDirFlag, 0o755); err != nil {
		t.Fatalf("snapshot: cannot create dir %s: %v", *rootDirFlag, err)
	}

	// Build snapshot file path, preserving subtest hierarchy.
	relPath := sanitizePath(name) + ".json"
	file := filepath.Join(*rootDirFlag, relPath)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatalf("snapshot: cannot create subdir: %v", err)
	}

	// Create snapshot if it doesn't exist yet.
	if _, err := os.Stat(file); os.IsNotExist(err) {
		if writeErr := os.WriteFile(file, b, 0o644); writeErr != nil {
			t.Fatalf("snapshot: write new snapshot: %v", writeErr)
		}
		t.Logf("[golden] created %s", rel(file))
		return
	} else if err != nil {
		t.Fatalf("snapshot: stat error: %v", err)
	}

	// Compare with existing snapshot.
	existing, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("snapshot: read error: %v", err)
	}
	if bytes.Equal(existing, b) {
		return // No difference; pass silently.
	}

	// If approval mode is active, update snapshot automatically.
	if isApprove() {
		if err := os.WriteFile(file, b, 0o644); err != nil {
			t.Fatalf("snapshot: approve write failed: %v", err)
		}
		t.Logf("[golden] updated %s", rel(file))
		return
	}

	// Otherwise, fail test and print a short diff summary.
	oldHash := sha256sum(existing)
	newHash := sha256sum(b)
	summary := DiffSummary(string(existing), string(b), 5)
	t.Fatalf("golden mismatch for %q\nfile: %s\nold: %s\nnew: %s\n\n%s\n(Hint) run: go test ./... -args --golden.approve or set GOLDEN_APPROVE=1\n",
		name, rel(file), oldHash, newHash, summary)
}

// sanitizePath keeps subtest hierarchy and replaces unsafe characters,
// while preserving original casing (A–Z, a–z).
func sanitizePath(name string) string {
	parts := strings.Split(name, "/")
	for i := range parts {
		parts[i] = sanitizeSegment(parts[i])
	}
	return filepath.ToSlash(filepath.Join(parts...))
}

// sanitizeSegment replaces characters unsafe for file paths but
// does not force lowercase, preserving the test name's original casing.
func sanitizeSegment(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z',
			r >= 'A' && r <= 'Z',
			r >= '0' && r <= '9',
			r == '-', r == '_':
			return r
		default:
			return '-'
		}
	}, s)
	s = strings.Trim(s, "-")
	if s == "" {
		s = "snapshot"
	}
	return s
}

// sha256sum returns a hex-encoded SHA-256 hash of the given bytes.
// Used to display snapshot differences concisely.
func sha256sum(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// rel returns a path relative to the current working directory
// for cleaner log output in test results.
func rel(p string) string {
	if wd, err := os.Getwd(); err == nil {
		if r, err := filepath.Rel(wd, p); err == nil {
			return r
		}
	}
	return p
}

// List walks through the snapshot directory and returns all JSON snapshot files.
// Useful for tooling or reporting purposes.
func List() ([]string, error) {
	var files []string
	err := filepath.WalkDir(*rootDirFlag, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(d.Name(), ".json") {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}
