package service_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"room-booking/internal/service"
)

func TestNewMockConferenceService(t *testing.T) {
	s := service.NewMockConferenceService()

	if s == nil {
		t.Error("NewMockConferenceService() should not return nil")
	}
}

func TestMockConferenceService_CreateConferenceLink_Success(t *testing.T) {
	s := service.NewMockConferenceService()
	ctx := context.Background()

	link, err := s.CreateConferenceLink(ctx)
	if err != nil {
		t.Fatalf("CreateConferenceLink() error = %v", err)
	}

	if link == "" {
		t.Error("CreateConferenceLink() returned empty string")
	}

	if !strings.HasPrefix(link, "https://conf.example.com/") {
		t.Errorf("CreateConferenceLink() link should start with 'https://conf.example.com/', got %s", link)
	}
}

func TestMockConferenceService_CreateConferenceLink_WithTimeout(t *testing.T) {
	s := service.NewMockConferenceService()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	link, err := s.CreateConferenceLink(ctx)
	if err != nil {
		t.Fatalf("CreateConferenceLink() error = %v", err)
	}

	if link == "" {
		t.Error("CreateConferenceLink() returned empty string")
	}
}

func TestMockConferenceService_CreateConferenceLink_ContextCancelled(t *testing.T) {
	s := service.NewMockConferenceService()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := s.CreateConferenceLink(ctx)
	if err == nil {
		t.Error("CreateConferenceLink() should return error when context is cancelled")
	}
}

func TestConferenceError_Error(t *testing.T) {
	err := service.ErrConferenceServiceUnavailable

	if err.Error() != "conference service unavailable" {
		t.Errorf("ConferenceError.Error() = %v, want 'conference service unavailable'", err.Error())
	}
}

func TestConferenceError_Is(t *testing.T) {
	err := service.ErrConferenceServiceUnavailable

	if !err.Is(service.ErrConferenceServiceUnavailable) {
		t.Error("ConferenceError.Is() should return true for ErrConferenceServiceUnavailable")
	}

	if err.Is(errors.New("other error")) {
		t.Error("ConferenceError.Is() should return false for other errors")
	}
}

func TestNewHTTPConferenceService(t *testing.T) {
	svc := service.NewHTTPConferenceService("https://api.example.com")

	if svc == nil {
		t.Error("NewHTTPConferenceService() should not return nil")
	}
}

func TestHTTPConferenceService_CreateConferenceLink_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got %s", r.Method)
		}
		if r.URL.Path != "/conferences" {
			t.Errorf("Expected /conferences path, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	svc := service.NewHTTPConferenceService(server.URL)
	ctx := context.Background()

	link, err := svc.CreateConferenceLink(ctx)
	if err != nil {
		t.Fatalf("CreateConferenceLink() error = %v", err)
	}

	if link == "" {
		t.Error("CreateConferenceLink() returned empty string")
	}
}

func TestHTTPConferenceService_CreateConferenceLink_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	svc := service.NewHTTPConferenceService(server.URL)
	ctx := context.Background()

	_, err := svc.CreateConferenceLink(ctx)
	if err == nil {
		t.Error("CreateConferenceLink() should return error on server error")
	}
}

func TestHTTPConferenceService_CreateConferenceLink_ConnectionError(t *testing.T) {
	svc := service.NewHTTPConferenceService("http://localhost:99999")
	ctx := context.Background()

	_, err := svc.CreateConferenceLink(ctx)
	if err == nil {
		t.Error("CreateConferenceLink() should return error on connection failure")
	}
}

func TestHTTPConferenceService_CreateConferenceLink_ContextCancelled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(1 * time.Second)
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	svc := service.NewHTTPConferenceService(server.URL)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := svc.CreateConferenceLink(ctx)
	if err == nil {
		t.Error("CreateConferenceLink() should return error when context is cancelled")
	}
}

func TestServiceErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		msg  string
	}{
		{"ErrRoomNotFound", service.ErrRoomNotFound, "room not found"},
		{"ErrSlotNotFound", service.ErrSlotNotFound, "slot not found"},
		{"ErrSlotAlreadyBooked", service.ErrSlotAlreadyBooked, "slot is already booked"},
		{"ErrSlotInPast", service.ErrSlotInPast, "cannot book a slot in the past"},
		{"ErrBookingNotFound", service.ErrBookingNotFound, "booking not found"},
		{"ErrCannotCancelOther", service.ErrCannotCancelOther, "cannot cancel another user's booking"},
		{"ErrAdminCannotBook", service.ErrAdminCannotBook, "admins cannot create bookings"},
		{"ErrScheduleExists", service.ErrScheduleExists, "schedule for this room already exists"},
		{"ErrInvalidDaysOfWeek", service.ErrInvalidDaysOfWeek, "daysOfWeek values must be between 1 and 7"},
		{"ErrTimeRequired", service.ErrTimeRequired, "startTime and endTime are required"},
		{"ErrEmailExists", service.ErrEmailExists, "email already exists"},
		{"ErrInvalidCredentials", service.ErrInvalidCredentials, "invalid credentials"},
		{"ErrEmailRequired", service.ErrEmailRequired, "email and password are required"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.msg {
				t.Errorf("%s.Error() = %v, want %v", tt.name, tt.err.Error(), tt.msg)
			}
		})
	}
}

func TestDummyUserIDs(t *testing.T) {
	if service.AdminUserID.String() != "00000000-0000-0000-0000-000000000001" {
		t.Errorf("AdminUserID = %v, want 00000000-0000-0000-0000-000000000001", service.AdminUserID)
	}

	if service.UserUserID.String() != "00000000-0000-0000-0000-000000000002" {
		t.Errorf("UserUserID = %v, want 00000000-0000-0000-0000-000000000002", service.UserUserID)
	}
}
