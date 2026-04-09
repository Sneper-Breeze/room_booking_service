package apierror_test

import (
	"net/http"
	"testing"

	"room-booking/pkg/apierror"
)

func TestAPIError_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      *apierror.APIError
		expected string
	}{
		{name: "InvalidRequest", err: apierror.ErrInvalidRequest, expected: "invalid request"},
		{name: "Unauthorized", err: apierror.ErrUnauthorized, expected: "unauthorized"},
		{name: "Forbidden", err: apierror.ErrForbidden, expected: "access denied"},
		{name: "NotFound", err: apierror.ErrNotFound, expected: "resource not found"},
		{name: "RoomNotFound", err: apierror.ErrRoomNotFound, expected: "room not found"},
		{name: "SlotNotFound", err: apierror.ErrSlotNotFound, expected: "slot not found"},
		{name: "SlotAlreadyBooked", err: apierror.ErrSlotAlreadyBooked, expected: "slot is already booked"},
		{name: "BookingNotFound", err: apierror.ErrBookingNotFound, expected: "booking not found"},
		{name: "ScheduleExists", err: apierror.ErrScheduleExists, expected: "schedule for this room already exists and cannot be changed"},
		{name: "Internal", err: apierror.ErrInternal, expected: "internal server error"},
		{name: "ConferenceServiceUnavailable", err: apierror.ErrConferenceServiceUnavailable, expected: "conference service is unavailable"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.expected {
				t.Errorf("APIError.Error() = %v, want %v", tt.err.Error(), tt.expected)
			}
		})
	}
}

func TestAPIError_HTTPStatus(t *testing.T) {
	tests := []struct {
		name     string
		err      *apierror.APIError
		expected int
	}{
		{name: "InvalidRequest", err: apierror.ErrInvalidRequest, expected: http.StatusBadRequest},
		{name: "Unauthorized", err: apierror.ErrUnauthorized, expected: http.StatusUnauthorized},
		{name: "Forbidden", err: apierror.ErrForbidden, expected: http.StatusForbidden},
		{name: "NotFound", err: apierror.ErrNotFound, expected: http.StatusNotFound},
		{name: "RoomNotFound", err: apierror.ErrRoomNotFound, expected: http.StatusNotFound},
		{name: "SlotNotFound", err: apierror.ErrSlotNotFound, expected: http.StatusNotFound},
		{name: "SlotAlreadyBooked", err: apierror.ErrSlotAlreadyBooked, expected: http.StatusConflict},
		{name: "BookingNotFound", err: apierror.ErrBookingNotFound, expected: http.StatusNotFound},
		{name: "ScheduleExists", err: apierror.ErrScheduleExists, expected: http.StatusConflict},
		{name: "Internal", err: apierror.ErrInternal, expected: http.StatusInternalServerError},
		{name: "ConferenceServiceUnavailable", err: apierror.ErrConferenceServiceUnavailable, expected: http.StatusBadGateway},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.HTTPStatus != tt.expected {
				t.Errorf("APIError.HTTPStatus = %v, want %v", tt.err.HTTPStatus, tt.expected)
			}
		})
	}
}

func TestAPIError_Code(t *testing.T) {
	tests := []struct {
		name     string
		err      *apierror.APIError
		expected string
	}{
		{name: "InvalidRequest", err: apierror.ErrInvalidRequest, expected: "INVALID_REQUEST"},
		{name: "Unauthorized", err: apierror.ErrUnauthorized, expected: "UNAUTHORIZED"},
		{name: "Forbidden", err: apierror.ErrForbidden, expected: "FORBIDDEN"},
		{name: "NotFound", err: apierror.ErrNotFound, expected: "NOT_FOUND"},
		{name: "RoomNotFound", err: apierror.ErrRoomNotFound, expected: "ROOM_NOT_FOUND"},
		{name: "SlotNotFound", err: apierror.ErrSlotNotFound, expected: "SLOT_NOT_FOUND"},
		{name: "SlotAlreadyBooked", err: apierror.ErrSlotAlreadyBooked, expected: "SLOT_ALREADY_BOOKED"},
		{name: "BookingNotFound", err: apierror.ErrBookingNotFound, expected: "BOOKING_NOT_FOUND"},
		{name: "ScheduleExists", err: apierror.ErrScheduleExists, expected: "SCHEDULE_EXISTS"},
		{name: "Internal", err: apierror.ErrInternal, expected: "INTERNAL_ERROR"},
		{name: "ConferenceServiceUnavailable", err: apierror.ErrConferenceServiceUnavailable, expected: "CONFERENCE_SERVICE_UNAVAILABLE"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Code != tt.expected {
				t.Errorf("APIError.Code = %v, want %v", tt.err.Code, tt.expected)
			}
		})
	}
}

func TestAPIError_CustomError(t *testing.T) {
	err := &apierror.APIError{
		Code:       "CUSTOM_ERROR",
		Message:    "custom error message",
		HTTPStatus: http.StatusTeapot,
	}

	if err.Error() != "custom error message" {
		t.Errorf("Custom APIError.Error() = %v, want 'custom error message'", err.Error())
	}

	if err.Code != "CUSTOM_ERROR" {
		t.Errorf("Custom APIError.Code = %v, want 'CUSTOM_ERROR'", err.Code)
	}

	if err.HTTPStatus != http.StatusTeapot {
		t.Errorf("Custom APIError.HTTPStatus = %v, want 418", err.HTTPStatus)
	}
}
