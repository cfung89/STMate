package db

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type sampleUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

func assertExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("expected path to exist: %s", path)
	} else if err != nil {
		t.Fatalf("failed to check path %s: %v", path, err)
	}
}

func TestReadDB(t *testing.T) {
	t.Run("returns zero value when file does not exist", func(t *testing.T) {
		tempDir := t.TempDir()
		missingPath := filepath.Join(tempDir, "test.json")

		res, err := readDB[sampleUser](missingPath)
		if err != nil {
			t.Fatalf("Expected: nil error. | Actual: '%v'.", err)
		}
		if res != (sampleUser{}) {
			t.Fatalf("Expected: empty struct. | Actual: '%+v'.", res)
		}
	})

	t.Run("returns zero value for empty or whitespace-only files", func(t *testing.T) {
		tempDir := t.TempDir()

		cases := []struct {
			name    string
			content []byte
		}{
			{"empty", []byte{}},
			{"spaces", []byte("   ")},
			{"whitespace", []byte("\n\t\r\n")},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				filePath := filepath.Join(tempDir, tc.name+".json")
				if err := os.WriteFile(filePath, tc.content, 0644); err != nil {
					t.Fatalf("Failed writing test file: %v", err)
				}

				res, err := readDB[map[string]sampleUser](filePath)
				if err != nil {
					t.Fatalf("Expected: nil error. | Actual: '%v'.", err)
				}
				if res != nil {
					t.Fatalf("Expected: nil map. | Actual: '%+v'.", res)
				}
			})
		}
	})

	t.Run("successfully unmarshals valid JSON into struct", func(t *testing.T) {
		tempDir := t.TempDir()
		filePath := filepath.Join(tempDir, "test.json")

		expected := sampleUser{ID: "1234", Username: "foo"}
		content := []byte(`{"id":"1234","username":"foo"}`)

		if err := os.WriteFile(filePath, content, 0644); err != nil {
			t.Fatalf("Failed to setup test file: %v", err)
		}

		res, err := readDB[sampleUser](filePath)
		if err != nil {
			t.Fatalf("Expected: no error. | Actual: '%v'.", err)
		}
		if res != expected {
			t.Errorf("Expected: '%+v'. | Actual: '%+v'.", expected, res)
		}
	})

	t.Run("returns error on invalid JSON syntax", func(t *testing.T) {
		tempDir := t.TempDir()
		filePath := filepath.Join(tempDir, "invalid.json")
		content := []byte(`{"id": "1234", username: invalid}`)

		if err := os.WriteFile(filePath, content, 0644); err != nil {
			t.Fatalf("Failed to setup test file: %v", err)
		}

		_, err := readDB[sampleUser](filePath)
		if err == nil {
			t.Fatal("Expected: JSON unmarshal error. | Got: 'nil'.")
		}
	})
}

func TestWriteDB(t *testing.T) {
	t.Run("successfully writes formatted JSON and cleans up temp file", func(t *testing.T) {
		tempDir := t.TempDir()
		filePath := filepath.Join(tempDir, "test.json")
		tempPath := filePath + ".tmp"

		data := map[string]sampleUser{
			"foo": {ID: "1234", Username: "foo"},
		}

		if err := writeDB(filePath, data); err != nil {
			t.Fatalf("writeDB failed: %v", err)
		}

		b, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("Target file was not created: %v", err)
		}
		if len(b) == 0 {
			t.Fatal("Target file is empty.")
		}

		if _, err := os.Stat(tempPath); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("Temporary file '%s' still exists.", tempPath)
		}
	})

	t.Run("overwrites existing file", func(t *testing.T) {
		tempDir := t.TempDir()
		filePath := filepath.Join(tempDir, "test.json")

		initial := sampleUser{ID: "1234", Username: "old"}
		updated := sampleUser{ID: "1234", Username: "new"}

		if err := writeDB(filePath, initial); err != nil {
			t.Fatalf("Initial write failed: %v", err)
		}
		if err := writeDB(filePath, updated); err != nil {
			t.Fatalf("Update write failed: %v", err)
		}

		res, err := readDB[sampleUser](filePath)
		if err != nil {
			t.Fatalf("Failed to read back file: %v", err)
		}
		if res != updated {
			t.Errorf("Expected: '%+v'. | Actual: '%+v'.", updated, res)
		}
	})

	t.Run("returns error when given unmarshalable type", func(t *testing.T) {
		tempDir := t.TempDir()
		filePath := filepath.Join(tempDir, "test.json")

		badData := make(chan int)

		if err := writeDB(filePath, badData); err == nil {
			t.Fatal("Expected: error marshaling channel. | Actual: 'nil'.")
		}

		if _, err := os.Stat(filePath); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("File should not have been created on marshal error.")
		}
	})

	t.Run("successfully auto-creates parent directories", func(t *testing.T) {
		tmpDir := t.TempDir()
		invalidPath := filepath.Join(tmpDir, "a", "b", "test.json")

		err := writeDB(invalidPath, map[string]string{"key": "val"})
		if err != nil {
			t.Fatalf("Expected no error when auto-creating directories, got: %v", err)
		}

		assertExists(t, invalidPath)
	})
}

func TestFullReadWrite(t *testing.T) {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "test.json")

	original := map[string]sampleUser{
		"1234": {ID: "1234", Username: "foo"},
		"4321": {ID: "4321", Username: "bar"},
	}

	if err := writeDB(filePath, original); err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	res, err := readDB[map[string]sampleUser](filePath)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	if !reflect.DeepEqual(original, res) {
		t.Fatalf("Expected: '%+v'.\nActual: '%+v'.", original, res)
	}
}
