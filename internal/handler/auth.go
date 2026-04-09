package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"room-booking/internal/service"
	"room-booking/pkg/apierror"
)

type DummyLoginRequest struct {
	Role string `json:"role"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) DummyLogin(c echo.Context) error {
	var req DummyLoginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": map[string]string{
				"code":    "INVALID_REQUEST",
				"message": "invalid request body",
			},
		})
	}

	if req.Role != "admin" && req.Role != "user" {
		return c.JSON(http.StatusBadRequest, apierror.ErrInvalidRequest)
	}

	token, err := h.authService.DummyLogin(req.Role)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, apierror.ErrInternal)
	}

	return c.JSON(http.StatusOK, map[string]string{"token": token})
}

func (h *Handler) Register(c echo.Context) error {
	var req RegisterRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, apierror.ErrInvalidRequest)
	}

	user, err := h.authService.Register(req.Email, req.Password, req.Role)
	if err != nil {
		if err == service.ErrEmailRequired {
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"error": map[string]string{
					"code":    "INVALID_REQUEST",
					"message": "email and password are required",
				},
			})
		}
		if err == service.ErrEmailExists {
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"error": map[string]string{
					"code":    "INVALID_REQUEST",
					"message": "email already exists",
				},
			})
		}
		return c.JSON(http.StatusInternalServerError, apierror.ErrInternal)
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"user": map[string]interface{}{
			"id":    user.ID,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

func (h *Handler) Login(c echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, apierror.ErrInvalidRequest)
	}

	token, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		if err == service.ErrEmailRequired || err == service.ErrInvalidCredentials {
			return c.JSON(http.StatusUnauthorized, map[string]interface{}{
				"error": map[string]string{
					"code":    "UNAUTHORIZED",
					"message": "invalid credentials",
				},
			})
		}
		return c.JSON(http.StatusInternalServerError, apierror.ErrInternal)
	}

	return c.JSON(http.StatusOK, map[string]string{"token": token})
}
