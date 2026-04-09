package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"room-booking/pkg/jwt"
)

type contextKey string

const (
	UserIDKey contextKey = "user_id"
	RoleKey   contextKey = "role"
)

type Middleware struct {
	jwtSecret string
}

func New(jwtSecret string) *Middleware {
	return &Middleware{jwtSecret: jwtSecret}
}

func Setup(e *echo.Echo, jwtSecret string) {
	m := New(jwtSecret)
	e.Use(m.JWTMiddleware())
}

func (m *Middleware) JWTMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return next(c)
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				return next(c)
			}

			token := parts[1]
			claims, err := jwt.ValidateToken(token, m.jwtSecret)
			if err != nil {
				return next(c)
			}

			ctx := context.WithValue(c.Request().Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, RoleKey, claims.Role)
			c.SetRequest(c.Request().WithContext(ctx))

			return next(c)
		}
	}
}

func GetUserID(c echo.Context) (uuid.UUID, bool) {
	if id, ok := c.Request().Context().Value(UserIDKey).(uuid.UUID); ok {
		return id, true
	}
	return uuid.Nil, false
}

func GetRole(c echo.Context) (string, bool) {
	if role, ok := c.Request().Context().Value(RoleKey).(string); ok {
		return role, true
	}
	return "", false
}

func RequireAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if _, ok := GetUserID(c); !ok {
			return c.JSON(http.StatusUnauthorized, map[string]interface{}{
				"error": map[string]string{
					"code":    "UNAUTHORIZED",
					"message": "unauthorized",
				},
			})
		}
		return next(c)
	}
}

func RequireRole(role string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if r, ok := GetRole(c); !ok || r != role {
				return c.JSON(http.StatusForbidden, map[string]interface{}{
					"error": map[string]string{
						"code":    "FORBIDDEN",
						"message": "access denied",
					},
				})
			}
			return next(c)
		}
	}
}

func GenerateTestToken(userID uuid.UUID, role, secret string) (string, error) {
	return jwt.GenerateToken(userID, role, secret)
}
