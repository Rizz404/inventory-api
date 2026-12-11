package utils

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestLegacyCostHashesStillVerify(t *testing.T) {
	legacy, err := bcrypt.GenerateFromPassword([]byte("old-password"), 14)
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPasswordHash("old-password", string(legacy)) {
		t.Fatal("hash created with the previous cost must still verify")
	}
	h, err := HashPassword("new-password")
	if err != nil || !CheckPasswordHash("new-password", h) {
		t.Fatalf("round trip failed: %v", err)
	}
}
