package handler

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"room-booking/internal/middleware"
	"room-booking/internal/service"
)

type CreateBookingRequest struct {
	SlotID               uuid.UUID `json:"slotId"`
	CreateConferenceLink bool      `json:"createConferenceLink"`
}

func (h *Handler) CreateBooking(c echo.Context) error {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]interface{}{
			"error": map[string]string{"code": "UNAUTHORIZED", "message": "unauthorized"},
		})
	}

	role, _ := middleware.GetRole(c)
	if role == "admin" {
		return c.JSON(http.StatusForbidden, map[string]interface{}{
			"error": map[string]string{"code": "FORBIDDEN", "message": "admins cannot create bookings"},
		})
	}

	var req CreateBookingRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": map[string]string{"code": "INVALID_REQUEST", "message": "invalid request body"},
		})
	}

	if req.SlotID == uuid.Nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": map[string]string{"code": "INVALID_REQUEST", "message": "slotId is required"},
		})
	}

	// creating fresh context here, might be overkill but whatever
	ctx := c.Request().Context()

	booking, err := h.bookingService.Create(service.CreateBookingParams{
		SlotID:               req.SlotID,
		UserID:               userID,
		CreateConferenceLink: req.CreateConferenceLink,
		Context:              ctx,
	})
	if err != nil {
		switch err {
		case service.ErrSlotNotFound:
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"error": map[string]string{"code": "SLOT_NOT_FOUND", "message": "slot not found"},
			})
		case service.ErrSlotAlreadyBooked:
			return c.JSON(http.StatusConflict, map[string]interface{}{
				"error": map[string]string{"code": "SLOT_ALREADY_BOOKED", "message": "slot is already booked"},
			})
		case service.ErrSlotInPast:
			return c.JSON(http.StatusBadRequest, map[string]interface{}{
				"error": map[string]string{"code": "INVALID_REQUEST", "message": "cannot book a slot in the past"},
			})
		default:
			if err == service.ErrConferenceServiceUnavailable {
				return c.JSON(http.StatusBadGateway, map[string]interface{}{
					"error": map[string]string{
						"code":    "CONFERENCE_SERVICE_UNAVAILABLE",
						"message": "conference service is unavailable",
					},
				})
			}
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"error": map[string]string{"code": "INTERNAL_ERROR", "message": "failed to create booking"},
			})
		}
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{"booking": booking})
}

func (h *Handler) ListBookings(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("pageSize"))

	result, err := h.bookingService.List(service.ListBookingsParams{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": map[string]string{"code": "INTERNAL_ERROR", "message": "failed to list bookings"},
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"bookings": result.Bookings,
		"pagination": map[string]int{
			"page":     result.Page,
			"pageSize": result.PageSize,
			"total":    result.Total,
		},
	})
}

func (h *Handler) MyBookings(c echo.Context) error {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]interface{}{
			"error": map[string]string{"code": "UNAUTHORIZED", "message": "unauthorized"},
		})
	}

	bookings, err := h.bookingService.ListByUserID(userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": map[string]string{"code": "INTERNAL_ERROR", "message": "failed to list bookings"},
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"bookings": bookings})
}

func (h *Handler) CancelBooking(c echo.Context) error {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]interface{}{
			"error": map[string]string{"code": "UNAUTHORIZED", "message": "unauthorized"},
		})
	}

	bookingID, err := uuid.Parse(c.Param("bookingId"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": map[string]string{"code": "INVALID_REQUEST", "message": "invalid booking id"},
		})
	}

	booking, err := h.bookingService.Cancel(bookingID, userID)
	if err != nil {
		switch err {
		case service.ErrBookingNotFound:
			return c.JSON(http.StatusNotFound, map[string]interface{}{
				"error": map[string]string{"code": "BOOKING_NOT_FOUND", "message": "booking not found"},
			})
		case service.ErrCannotCancelOther:
			return c.JSON(http.StatusForbidden, map[string]interface{}{
				"error": map[string]string{"code": "FORBIDDEN", "message": "cannot cancel another user's booking"},
			})
		default:
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"error": map[string]string{"code": "INTERNAL_ERROR", "message": "failed to cancel booking"},
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"booking": booking})
}
