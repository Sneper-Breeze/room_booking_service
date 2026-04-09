package handler

import (
	"net/http"

	"room-booking/internal/service"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type CreateScheduleRequest struct {
	RoomID     uuid.UUID `json:"-"`
	DaysOfWeek []int     `json:"daysOfWeek"`
	StartTime  string    `json:"startTime"`
	EndTime    string    `json:"endTime"`
}

func (h *Handler) GetSchedule(c echo.Context) error {
	roomID, err := uuid.Parse(c.Param("roomId"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": map[string]string{"code": "INVALID_REQUEST", "message": "invalid room id"},
		})
	}

	schedule, err := h.scheduleService.GetByRoomID(roomID)

	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{
			"error": map[string]string{"code": "NOT_FOUND", "message": "no schedule for this room"},
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"schedule": schedule,
	})
}

func (h *Handler) CreateSchedule(c echo.Context) error {
	roomID, err := uuid.Parse(c.Param("roomId"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": map[string]string{"code": "INVALID_REQUEST", "message": "invalid room id"},
		})
	}

	var req CreateScheduleRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": map[string]string{"code": "INVALID_REQUEST", "message": "invalid request body"},
		})
	}

	schedule, err := h.scheduleService.Create(roomID, req.DaysOfWeek, req.StartTime, req.EndTime)
	if err != nil {
		switch err {
		case service.ErrRoomNotFound:
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"error": map[string]string{"code": "ROOM_NOT_FOUND", "message": "room not found"},
			})
		case service.ErrScheduleExists:
			return c.JSON(http.StatusConflict, map[string]interface{}{
				"error": map[string]string{
					"code":    "SCHEDULE_EXISTS",
					"message": "schedule for this room already exists and cannot be changed",
				},
			})
		case service.ErrInvalidDaysOfWeek:
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"error": map[string]string{"code": "INVALID_REQUEST", "message": "daysOfWeek values must be between 1 and 7"},
			})
		case service.ErrTimeRequired:
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"error": map[string]string{"code": "INVALID_REQUEST", "message": "startTime and endTime are required"},
			})
		default:
			if err.Error() == "daysOfWeek is required" {
				return c.JSON(http.StatusBadRequest, map[string]interface{}{
					"error": map[string]string{"code": "INVALID_REQUEST", "message": "daysOfWeek is required"},
				})
			}
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"error": map[string]string{"code": "INTERNAL_ERROR", "message": "failed to create schedule"},
			})
		}
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{"schedule": schedule})
}
