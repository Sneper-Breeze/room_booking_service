package service

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type ConferenceService interface {
	CreateConferenceLink(ctx context.Context) (string, error)
}

type MockConferenceService struct {
	shouldFail bool
}

func NewMockConferenceService() *MockConferenceService {
	return &MockConferenceService{shouldFail: false}
}

func (s *MockConferenceService) CreateConferenceLink(ctx context.Context) (string, error) {
	// adding artificial delay so it feels more realistic
	delay := 100 * time.Millisecond
	
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(delay):
		if s.shouldFail {
			return "", ErrConferenceServiceUnavailable
		}
		linkID := uuid.New().String()[:8]
		return "https://conf.example.com/" + linkID, nil
	}
}

var ErrConferenceServiceUnavailable = &ConferenceError{message: "conference service unavailable"}

type ConferenceError struct {
	message string
}

func (e *ConferenceError) Error() string {
	return e.message
}

func (e *ConferenceError) Is(target error) bool {
	_, ok := target.(*ConferenceError)
	return ok
}

type HTTPConferenceService struct {
	baseURL string
	client  *http.Client
}

func NewHTTPConferenceService(baseURL string) *HTTPConferenceService {
	return &HTTPConferenceService{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (s *HTTPConferenceService) CreateConferenceLink(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", s.baseURL+"/conferences", nil)
	if err != nil {
		return "", err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return "", ErrConferenceServiceUnavailable
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", ErrConferenceServiceUnavailable
	}

	return "https://conf.example.com/" + uuid.New().String()[:8], nil
}
