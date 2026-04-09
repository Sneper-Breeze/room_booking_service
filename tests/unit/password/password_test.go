package password_test

import (
	"testing"

	"room-booking/pkg/password"
)

func TestHashPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
	}{
		{"simple password", "password123"},
		{"empty password", ""},
		{"long password", "thisisaverylongpasswordwithmanycharacters1234567890"},
		{"special chars", "p@$$w0rd!#$%^&*()"},
		{"unicode password", "пароль123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := password.HashPassword(tt.password)
			if err != nil {
				t.Fatalf("HashPassword() error = %v", err)
			}
			if hash == "" {
				t.Error("HashPassword() returned empty string")
			}
			if hash == tt.password {
				t.Error("HashPassword() should not return plain password")
			}
		})
	}
}

func TestHashPassword_DifferentHashes(t *testing.T) {
	pass := "samepassword"
	hash1, _ := password.HashPassword(pass)
	hash2, _ := password.HashPassword(pass)

	if hash1 == hash2 {
		t.Error("HashPassword() should generate different hashes for same password")
	}
}

func TestCheckPassword(t *testing.T) {
	pass := "testpassword123"
	hash, err := password.HashPassword(pass)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	tests := []struct {
		name     string
		password string
		hash     string
		expected bool
	}{
		{"correct password", pass, hash, true},
		{"wrong password", "wrongpassword", hash, false},
		{"empty password", "", hash, false},
		{"empty hash", pass, "", false},
		{"invalid hash format", pass, "invalid-hash", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := password.CheckPassword(tt.password, tt.hash)
			if result != tt.expected {
				t.Errorf("CheckPassword() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestCheckPassword_DifferentPasswords(t *testing.T) {
	hash, _ := password.HashPassword("password1")

	if password.CheckPassword("password2", hash) {
		t.Error("CheckPassword() should return false for different passwords")
	}
}

func TestPasswordFunctions_Integration(t *testing.T) {
	original := "mySecretPassword123"

	hash, err := password.HashPassword(original)
	if err != nil {
		t.Fatalf("HashPassword() failed: %v", err)
	}

	if !password.CheckPassword(original, hash) {
		t.Error("CheckPassword() should return true for correct password")
	}

	if password.CheckPassword("wrongPassword", hash) {
		t.Error("CheckPassword() should return false for wrong password")
	}
}
