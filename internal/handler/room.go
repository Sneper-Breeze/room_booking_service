package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"room-booking/internal/middleware"
	"room-booking/internal/service"
)

func (h *Handler) CreateRoom(c echo.Context) error {
	var req struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
		Capacity    *int    `json:"capacity"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": map[string]string{"code": "INVALID_REQUEST", "message": "invalid request body"},
		})
	}

	room, err := h.roomService.Create(req.Name, req.Description, req.Capacity)
	if err != nil {
		if err.Error() == "name is required" {
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"error": map[string]string{"code": "INVALID_REQUEST", "message": err.Error()},
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": map[string]string{"code": "INTERNAL_ERROR", "message": "failed to create room"},
		})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{"room": room})
}

func (h *Handler) ListRooms(c echo.Context) error {
	rooms, err := h.roomService.List()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": map[string]string{"code": "INTERNAL_ERROR", "message": "failed to list rooms"},
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"rooms": rooms})
}

func (h *Handler) GetRoom(c echo.Context) error {
	roomID, err := uuid.Parse(c.Param("roomId"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": map[string]string{"code": "INVALID_REQUEST", "message": "invalid room id"},
		})
	}

	room, err := h.roomService.GetByID(roomID)
	if err != nil {
		if err == service.ErrRoomNotFound {
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"error": map[string]string{"code": "ROOM_NOT_FOUND", "message": "room not found"},
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": map[string]string{"code": "INTERNAL_ERROR", "message": "failed to get room"},
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"room": room})
}

func (h *Handler) GetUserID(c echo.Context) (uuid.UUID, bool) {
	return middleware.GetUserID(c)
}

func (h *Handler) GetRole(c echo.Context) (string, bool) {
	return middleware.GetRole(c)
}
