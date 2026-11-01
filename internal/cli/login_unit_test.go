package cli

// Unit tests for the standalone function in client.go: writeTokenFile.
//
// Every test works inside its own t.TempDir(). Nothing touches os.Args,
// http.DefaultClient, stdout or the working directory, so these tests are
// safe to run in parallel.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func tokenPathIn(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "token.json")
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read %s: %v", path, err)
	}
	return string(b)
}

func assertExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("expected path to exist: %s", path)
	} else if err != nil {
		t.Fatalf("failed to check path %s: %v", path, err)
	}
}

func assertNotExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("expected %s not to exist (stat err: %v)", path, err)
	}
}

func TestWriteTokenFile_ExactFormat(t *testing.T) {
	t.Parallel()
	path := tokenPathIn(t)

	if err := writeToken(path, map[string]string{"token": "t", "expiry": "e"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Two-space indent, keys sorted, no trailing newline.
	want := "{\n  \"expiry\": \"e\",\n  \"token\": \"t\"\n}"
	if got := mustRead(t, path); got != want {
		t.Errorf("file contents:\n%q\nwant:\n%q", got, want)
	}
}

func TestWriteTokenFile_RoundTrip(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data map[string]string
	}{
		{"typical", map[string]string{"token": "abc123", "expiry": "2030-01-01T00:00:00Z"}},
		{"empty values", map[string]string{"token": "", "expiry": ""}},
		{"empty map", map[string]string{}},
		{"quotes and backslashes", map[string]string{"token": `a"b\c`, "expiry": "e"}},
		{"newlines and tabs", map[string]string{"token": "line1\nline2\ttab", "expiry": "e"}},
		{"unicode", map[string]string{"token": "tøkén-日本語-🔑", "expiry": "e"}},
		{"very long value", map[string]string{"token": string(make([]byte, 100000)), "expiry": "e"}},
		{"extra keys", map[string]string{"token": "t", "expiry": "e", "other": "o"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			path := tokenPathIn(t)

			if err := writeToken(path, tc.data); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			var got map[string]string
			if err := json.Unmarshal([]byte(mustRead(t, path)), &got); err != nil {
				t.Fatalf("file is not valid JSON: %v", err)
			}
			if !reflect.DeepEqual(got, tc.data) {
				t.Errorf("round-trip mismatch:\n got  %v\n want %v", got, tc.data)
			}
		})
	}
}

func TestWriteTokenFile_LeavesNoTempFileBehind(t *testing.T) {
	t.Parallel()
	path := tokenPathIn(t)

	if err := writeToken(path, map[string]string{"token": "t"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertNotExists(t, path+".tmp")
}

func TestWriteTokenFile_ReplacesExistingFile(t *testing.T) {
	t.Parallel()
	path := tokenPathIn(t)
	if err := os.WriteFile(path, []byte(`{"token":"old"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := writeToken(path, map[string]string{"token": "new"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got map[string]string
	if err := json.Unmarshal([]byte(mustRead(t, path)), &got); err != nil {
		t.Fatalf("file is not valid JSON: %v", err)
	}
	if got["token"] != "new" || len(got) != 1 {
		t.Errorf("got %v, want only token=new", got)
	}
}

func TestWriteTokenFile_OverwritesStaleTempFile(t *testing.T) {
	t.Parallel()
	path := tokenPathIn(t)
	// Simulates a leftover .tmp file from an earlier crashed run.
	if err := os.WriteFile(path+".tmp", []byte("stale junk"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := writeToken(path, map[string]string{"token": "t"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got map[string]string
	if err := json.Unmarshal([]byte(mustRead(t, path)), &got); err != nil {
		t.Fatalf("file is not valid JSON: %v", err)
	}
	if got["token"] != "t" {
		t.Errorf("got %v", got)
	}
	assertNotExists(t, path+".tmp")
}

func TestWriteTokenFile_AutoCreatesParentDirectory(t *testing.T) {
	t.Parallel()

	// A nested path where "does-not-exist" folder is not created beforehand
	path := filepath.Join(t.TempDir(), "does-not-exist", "token.json")

	// Call writeToken — it should now succeed by auto-creating the directory
	err := writeToken(path, map[string]string{"token": "my-secret-token"})
	if err != nil {
		t.Fatalf("expected no error when auto-creating parent directory, got: %v", err)
	}

	// Verify that the file was actually written successfully
	assertExists(t, path)
}

// If the temp-file write fails, the existing token must be left untouched.
// The failure is simulated by putting a directory where the .tmp file would go.
func TestWriteTokenFile_FailedTempWriteKeepsExistingFile(t *testing.T) {
	t.Parallel()
	path := tokenPathIn(t)
	const original = `{"token":"original"}`
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path+".tmp", 0o755); err != nil {
		t.Fatal(err)
	}

	if err := writeToken(path, map[string]string{"token": "new"}); err == nil {
		t.Fatal("expected an error when the temp file can't be written")
	}

	if got := mustRead(t, path); got != original {
		t.Errorf("existing file was modified: %q", got)
	}
}

// If the final rename fails, an error must be returned.
// Simulated by making the destination path a directory.
func TestWriteTokenFile_RenameFailureReturnsError(t *testing.T) {
	t.Parallel()
	path := tokenPathIn(t)
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := writeToken(path, map[string]string{"token": "t"}); err == nil {
		t.Fatal("expected an error when the destination can't be replaced")
	}

	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		t.Errorf("destination directory should be untouched (stat err: %v)", err)
	}
}
