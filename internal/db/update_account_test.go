package db

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cfung89/stmate/internal/model"
)

func TestUpdateAccountSaveFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "users.json")
	store, err := NewUserStore(path)
	if err != nil {
		t.Fatal(err)
	}
	user := model.NewUser("Original", "original@example.com", "hash")
	if err := store.Add(*user); err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}
	store.filePath = filepath.Join(blocked, "users.json")
	if err := store.UpdateAccount(user.ID, "name", "Changed"); err == nil {
		t.Fatal("expected save failure")
	}
	saved, _ := store.GetByID(user.ID)
	if saved.Name != "Original" {
		t.Fatal("failed save changed in-memory account")
	}
	reloaded, err := NewUserStore(path)
	if err != nil {
		t.Fatal(err)
	}
	saved, _ = reloaded.GetByID(user.ID)
	if saved.Name != "Original" {
		t.Fatal("failed save changed persisted account")
	}
}
