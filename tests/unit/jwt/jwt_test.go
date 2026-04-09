package jwt_test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	jwtpkg "room-booking/pkg/jwt"
)

func TestGenerateToken(t *testing.T) {
	userID := uuid.New()
	role := "user"
	secret := "test-secret"

	tokenString, err := jwtpkg.GenerateToken(userID, role, secret)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	if tokenString == "" {
		t.Error("GenerateToken() returned empty string")
	}
}

func TestGenerateToken_DifferentTokens(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"

	token1, _ := jwtpkg.GenerateToken(userID, "admin", secret)
	token2, _ := jwtpkg.GenerateToken(userID, "user", secret)

	if token1 == token2 {
		t.Error("GenerateToken() should generate different tokens for different roles")
	}
}

func TestGenerateToken_WithDifferentSecrets(t *testing.T) {
	userID := uuid.New()

	token1, _ := jwtpkg.GenerateToken(userID, "admin", "secret1")
	token2, _ := jwtpkg.GenerateToken(userID, "admin", "secret2")

	if token1 == token2 {
		t.Error("GenerateToken() should generate different tokens for different secrets")
	}
}

func TestValidateToken_ValidToken(t *testing.T) {
	userID := uuid.New()
	role := "admin"
	secret := "test-secret"

	tokenString, err := jwtpkg.GenerateToken(userID, role, secret)
	if err != nil {
		t.Fatalf("GenerateToken() failed: %v", err)
	}

	claims, err := jwtpkg.ValidateToken(tokenString, secret)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("ValidateToken() UserID = %v, want %v", claims.UserID, userID)
	}

	if claims.Role != role {
		t.Errorf("ValidateToken() Role = %v, want %v", claims.Role, role)
	}
}

func TestValidateToken_InvalidSecret(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"
	wrongSecret := "wrong-secret"

	tokenString, _ := jwtpkg.GenerateToken(userID, "user", secret)

	_, err := jwtpkg.ValidateToken(tokenString, wrongSecret)
	if err == nil {
		t.Error("ValidateToken() should return error for wrong secret")
	}
}

func TestValidateToken_InvalidToken(t *testing.T) {
	_, err := jwtpkg.ValidateToken("invalid-token-string", "secret")
	if err == nil {
		t.Error("ValidateToken() should return error for invalid token")
	}
}

func TestValidateToken_EmptyToken(t *testing.T) {
	_, err := jwtpkg.ValidateToken("", "secret")
	if err == nil {
		t.Error("ValidateToken() should return error for empty token")
	}
}

func TestValidateToken_ExpiredToken(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"

	claims := &jwtpkg.Claims{
		UserID: userID,
		Role:   "user",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(secret))

	_, err := jwtpkg.ValidateToken(tokenString, secret)
	if err == nil {
		t.Error("ValidateToken() should return error for expired token")
	}
}

func TestValidateToken_MalformedToken(t *testing.T) {
	_, err := jwtpkg.ValidateToken("not.a.valid.jwtpkg.token", "secret")
	if err == nil {
		t.Error("ValidateToken() should return error for malformed token")
	}
}

func TestGenerateAndValidate_Integration(t *testing.T) {
	testCases := []struct {
		name string
		role string
	}{
		{"admin user", "admin"},
		{"regular user", "user"},
	}

	secret := "integration-test-secret"

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			userID := uuid.New()

			token, err := jwtpkg.GenerateToken(userID, tc.role, secret)
			if err != nil {
				t.Fatalf("GenerateToken() failed: %v", err)
			}

			claims, err := jwtpkg.ValidateToken(token, secret)
			if err != nil {
				t.Fatalf("ValidateToken() failed: %v", err)
			}

			if claims.UserID != userID {
				t.Errorf("UserID mismatch: got %v, want %v", claims.UserID, userID)
			}

			if claims.Role != tc.role {
				t.Errorf("Role mismatch: got %v, want %v", claims.Role, tc.role)
			}
		})
	}
}
