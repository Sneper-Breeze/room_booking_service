package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"room-booking/internal/middleware"
	"room-booking/pkg/jwt"
)

func TestNew(t *testing.T) {
	secret := "test-secret"
	m := middleware.New(secret)

	if m == nil {
		t.Error("New() should not return nil")
	}
}

func TestGetUserID(t *testing.T) {
	e := echo.New()
	userID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID)
	c.SetRequest(req.WithContext(ctx))

	result, ok := middleware.GetUserID(c)
	if !ok {
		t.Error("GetUserID() should return true when user_id is set")
	}
	if result != userID {
		t.Errorf("GetUserID() = %v, want %v", result, userID)
	}
}

func TestGetUserID_NotSet(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	_, ok := middleware.GetUserID(c)
	if ok {
		t.Error("GetUserID() should return false when user_id is not set")
	}
}

func TestGetRole(t *testing.T) {
	e := echo.New()
	role := "admin"

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	ctx := context.WithValue(req.Context(), middleware.RoleKey, role)
	c.SetRequest(req.WithContext(ctx))

	result, ok := middleware.GetRole(c)
	if !ok {
		t.Error("GetRole() should return true when role is set")
	}
	if result != role {
		t.Errorf("GetRole() = %v, want %v", result, role)
	}
}

func TestGetRole_NotSet(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	_, ok := middleware.GetRole(c)
	if ok {
		t.Error("GetRole() should return false when role is not set")
	}
}

func TestRequireAuth_WithAuth(t *testing.T) {
	e := echo.New()
	userID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID)
	c.SetRequest(req.WithContext(ctx))

	handler := middleware.RequireAuth(func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	err := handler(c)
	if err != nil {
		t.Fatalf("RequireAuth() error = %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("RequireAuth() status = %v, want %v", rec.Code, http.StatusOK)
	}
}

func TestRequireAuth_WithoutAuth(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := middleware.RequireAuth(func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	err := handler(c)
	if err != nil {
		t.Fatalf("RequireAuth() error = %v", err)
	}
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("RequireAuth() status = %v, want %v", rec.Code, http.StatusUnauthorized)
	}
}

func TestRequireRole_WithCorrectRole(t *testing.T) {
	e := echo.New()
	role := "admin"

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	ctx := context.WithValue(req.Context(), middleware.RoleKey, role)
	c.SetRequest(req.WithContext(ctx))

	handler := middleware.RequireRole("admin")(func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	err := handler(c)
	if err != nil {
		t.Fatalf("RequireRole() error = %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("RequireRole() status = %v, want %v", rec.Code, http.StatusOK)
	}
}

func TestRequireRole_WithWrongRole(t *testing.T) {
	e := echo.New()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	ctx := context.WithValue(req.Context(), middleware.RoleKey, "user")
	c.SetRequest(req.WithContext(ctx))

	handler := middleware.RequireRole("admin")(func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	err := handler(c)
	if err != nil {
		t.Fatalf("RequireRole() error = %v", err)
	}
	if rec.Code != http.StatusForbidden {
		t.Errorf("RequireRole() status = %v, want %v", rec.Code, http.StatusForbidden)
	}
}

func TestRequireRole_NoRole(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := middleware.RequireRole("admin")(func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	err := handler(c)
	if err != nil {
		t.Fatalf("RequireRole() error = %v", err)
	}
	if rec.Code != http.StatusForbidden {
		t.Errorf("RequireRole() status = %v, want %v", rec.Code, http.StatusForbidden)
	}
}

func TestJWTMiddleware_ValidToken(t *testing.T) {
	e := echo.New()
	secret := "test-secret"
	userID := uuid.New()
	role := "admin"

	token, err := jwt.GenerateToken(userID, role, secret)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	m := middleware.New(secret)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := m.JWTMiddleware()(func(c echo.Context) error {
		uid, ok := middleware.GetUserID(c)
		if !ok {
			t.Error("GetUserID() should return true with valid token")
		}
		if uid != userID {
			t.Errorf("GetUserID() = %v, want %v", uid, userID)
		}
		return c.NoContent(http.StatusOK)
	})

	err = handler(c)
	if err != nil {
		t.Fatalf("JWTMiddleware() error = %v", err)
	}
}

func TestJWTMiddleware_InvalidToken(t *testing.T) {
	e := echo.New()
	m := middleware.New("test-secret")

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := m.JWTMiddleware()(func(c echo.Context) error {
		_, ok := middleware.GetUserID(c)
		if ok {
			t.Error("GetUserID() should return false with invalid token")
		}
		return c.NoContent(http.StatusOK)
	})

	err := handler(c)
	if err != nil {
		t.Fatalf("JWTMiddleware() error = %v", err)
	}
}

func TestGenerateTestToken(t *testing.T) {
	userID := uuid.New()
	role := "user"
	secret := "test-secret"

	token, err := middleware.GenerateTestToken(userID, role, secret)
	if err != nil {
		t.Fatalf("GenerateTestToken() error = %v", err)
	}

	if token == "" {
		t.Error("GenerateTestToken() returned empty string")
	}

	claims, err := jwt.ValidateToken(token, secret)
	if err != nil {
		t.Fatalf("ValidateToken() failed: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("UserID = %v, want %v", claims.UserID, userID)
	}
	if claims.Role != role {
		t.Errorf("Role = %v, want %v", claims.Role, role)
	}
}
