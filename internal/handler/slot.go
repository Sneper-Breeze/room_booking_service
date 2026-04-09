package handler

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"room-booking/internal/service"
)

func (h *Handler) ListSlots(c echo.Context) error {
	roomIDParam := c.Param("roomId")
	roomID, err := uuid.Parse(roomIDParam)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": map[string]string{"code": "INVALID_REQUEST", "message": "invalid room id"},
		})
	}

	dateStr := c.QueryParam("date")
	if dateStr == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": map[string]string{"code": "INVALID_REQUEST", "message": "date parameter is required"},
		})
	}

	// parsing the date string
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": map[string]string{"code": "INVALID_REQUEST", "message": "invalid date format, use YYYY-MM-DD"},
		})
	}

	slots, err := h.slotService.ListByRoomAndDate(roomID, date)
	if err != nil {
		if err == service.ErrRoomNotFound {
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"error": map[string]string{"code": "ROOM_NOT_FOUND", "message": "room not found"},
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": map[string]string{"code": "INTERNAL_ERROR", "message": "failed to get slots"},
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"slots": slots})
}
