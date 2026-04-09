package apierror

import (
	"net/http"
)

type APIError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"-"`
}

func (e *APIError) Error() string {
	return e.Message
}

var (
	ErrInvalidRequest = &APIError{
		Code:       "INVALID_REQUEST",
		Message:    "invalid request",
		HTTPStatus: http.StatusBadRequest,
	}
	ErrUnauthorized = &APIError{
		Code:       "UNAUTHORIZED",
		Message:    "unauthorized",
		HTTPStatus: http.StatusUnauthorized,
	}
	ErrForbidden = &APIError{
		Code:       "FORBIDDEN",
		Message:    "access denied",
		HTTPStatus: http.StatusForbidden,
	}
	ErrNotFound = &APIError{
		Code:       "NOT_FOUND",
		Message:    "resource not found",
		HTTPStatus: http.StatusNotFound,
	}
	ErrRoomNotFound = &APIError{
		Code:       "ROOM_NOT_FOUND",
		Message:    "room not found",
		HTTPStatus: http.StatusNotFound,
	}
	ErrSlotNotFound = &APIError{
		Code:       "SLOT_NOT_FOUND",
		Message:    "slot not found",
		HTTPStatus: http.StatusNotFound,
	}
	ErrSlotAlreadyBooked = &APIError{
		Code:       "SLOT_ALREADY_BOOKED",
		Message:    "slot is already booked",
		HTTPStatus: http.StatusConflict,
	}
	ErrBookingNotFound = &APIError{
		Code:       "BOOKING_NOT_FOUND",
		Message:    "booking not found",
		HTTPStatus: http.StatusNotFound,
	}
	ErrScheduleExists = &APIError{
		Code:       "SCHEDULE_EXISTS",
		Message:    "schedule for this room already exists and cannot be changed",
		HTTPStatus: http.StatusConflict,
	}
	ErrInternal = &APIError{
		Code:       "INTERNAL_ERROR",
		Message:    "internal server error",
		HTTPStatus: http.StatusInternalServerError,
	}
	ErrConferenceServiceUnavailable = &APIError{
		Code:       "CONFERENCE_SERVICE_UNAVAILABLE",
		Message:    "conference service is unavailable",
		HTTPStatus: http.StatusBadGateway,
	}
)
