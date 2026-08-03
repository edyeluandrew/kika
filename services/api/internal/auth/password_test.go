package auth

import "testing"

func TestValidatePasswordStrength(t *testing.T) {
	if err := ValidatePasswordStrength("short1"); err == nil {
		t.Fatal("expected short password to fail")
	}
	if err := ValidatePasswordStrength("onlyletters"); err == nil {
		t.Fatal("expected letter-only password to fail")
	}
	if err := ValidatePasswordStrength("ValidPass1"); err != nil {
		t.Fatalf("expected valid password, got %v", err)
	}
}

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("ValidPass1")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if !CheckPassword(hash, "ValidPass1") {
		t.Fatal("expected password to match")
	}
	if CheckPassword(hash, "WrongPass1") {
		t.Fatal("expected wrong password to fail")
	}
}
