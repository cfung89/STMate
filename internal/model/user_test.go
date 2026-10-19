package model

import (
	"testing"

	"github.com/google/uuid"
)

// Goal: Create a user with its own identity and the supplied account details.
// Inputs: A name, an email, and an already stored password hash.
// Assertion Expected: UUIDs are nonzero and distinct, fields are preserved, and favourites start empty.
func TestNewUser(t *testing.T) {
	user := NewUser("User Name", "user@example.com", "stored-password-hash")

	if user.ID == uuid.Nil {
		t.Fatal("NewUser returned a zero UUID")
	}
	if _, err := uuid.Parse(user.ID.String()); err != nil {
		t.Fatalf("Invalid user UUID: %v", err)
	}

	if user.Name != "User Name" || user.Email != "user@example.com" || user.PasswordHash != "stored-password-hash" {
		t.Fatalf("Supplied user fields were not preserved")
	}
	if user.Favourites == nil || len(user.Favourites) != 0 {
		t.Errorf("Expected initialized, empty favourites; got %v", user.Favourites)
	}

	other := NewUser("User Name", "user@example.com", "stored-password-hash")
	if other.ID == uuid.Nil || other.ID == user.ID {
		t.Error("Each new user must have a distinct, nonzero UUID")
	}
}
