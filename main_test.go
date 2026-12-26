package main

import "testing"

func strPtr(s string) *string { return &s }

func TestJWTRoundTrip(t *testing.T) {
	token := signJWT("demo@example.com")
	if !verifyJWT(token) {
		t.Fatal("expected valid JWT to verify")
	}
}

func TestTamperedJWTRejected(t *testing.T) {
	token := signJWT("demo@example.com")
	if verifyJWT(token[:len(token)-2] + "xx") {
		t.Fatal("expected tampered JWT to be rejected")
	}
}

func TestValidateTask(t *testing.T) {
	valid := TaskInput{Title: strPtr("Learn APIs"), Priority: strPtr("high")}
	if errs := validateTask(valid, false); len(errs) != 0 {
		t.Fatalf("expected no errors, got %v", errs)
	}
	invalid := TaskInput{Title: strPtr("x"), Priority: strPtr("urgent")}
	if errs := validateTask(invalid, false); len(errs) != 2 {
		t.Fatalf("expected 2 errors, got %v", errs)
	}
}

// Run: go test ./...
