package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"room-booking/internal/model"
	"room-booking/internal/repository"
)

var (
	ErrSlotNotFound      = errors.New("slot not found")
	ErrSlotAlreadyBooked = errors.New("slot is already booked")
	ErrSlotInPast        = errors.New("cannot book a slot in the past")
	ErrBookingNotFound   = errors.New("booking not found")
	ErrCannotCancelOther = errors.New("cannot cancel another user's booking")
	ErrAdminCannotBook   = errors.New("admins cannot create bookings")
)

type BookingService struct {
	bookingRepo       *repository.BookingRepository
	slotRepo          *repository.SlotRepository
	conferenceService ConferenceService
}

func NewBookingService(db *sqlx.DB, conferenceService ConferenceService) *BookingService {
	return &BookingService{
		bookingRepo:       repository.NewBookingRepository(db),
		slotRepo:          repository.NewSlotRepository(db),
		conferenceService: conferenceService,
	}
}

type CreateBookingParams struct {
	SlotID               uuid.UUID
	UserID               uuid.UUID
	CreateConferenceLink bool
	Context              context.Context
}

func (s *BookingService) Create(params CreateBookingParams) (*model.Booking, error) {
	slot, err := s.slotRepo.GetByID(params.SlotID)
	if err != nil {
		return nil, ErrSlotNotFound
	}

	if slot.StartTime.Before(time.Now().UTC()) {
		return nil, ErrSlotInPast
	}

	isBooked, _ := s.bookingRepo.IsSlotBooked(params.SlotID)
	if isBooked {
		return nil, ErrSlotAlreadyBooked
	}

	booking := &model.Booking{
		ID:     uuid.New(),
		SlotID: params.SlotID,
		UserID: params.UserID,
		Status: "active",
	}

	if params.CreateConferenceLink {
		ctx := params.Context
		if ctx == nil {
			ctx = context.Background()
		}
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		link, err := s.conferenceService.CreateConferenceLink(ctx)
		if err != nil {
			return nil, err
		}
		booking.ConferenceLink = &link
	}

	if err := s.bookingRepo.Create(booking); err != nil {
		return nil, err
	}

	return booking, nil
}

type ListBookingsParams struct {
	Page     int
	PageSize int
}

type PaginatedBookings struct {
	Bookings  []model.Booking
	Total     int
	Page      int
	PageSize  int
}

func (s *BookingService) List(params ListBookingsParams) (*PaginatedBookings, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 {
		params.PageSize = 20
	}
	if params.PageSize > 100 {
		params.PageSize = 100
	}

	bookings, total, err := s.bookingRepo.List(params.Page, params.PageSize)
	if err != nil {
		return nil, err
	}

	return &PaginatedBookings{
		Bookings: bookings,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}

func (s *BookingService) ListByUserID(userID uuid.UUID) ([]model.Booking, error) {
	return s.bookingRepo.ListByUserID(userID)
}

func (s *BookingService) Cancel(bookingID, userID uuid.UUID) (*model.Booking, error) {
	booking, err := s.bookingRepo.GetByID(bookingID)
	if err != nil {
		return nil, ErrBookingNotFound
	}

	if booking.UserID != userID {
		return nil, ErrCannotCancelOther
	}

	if booking.Status == "cancelled" {
		return booking, nil
	}

	if err := s.bookingRepo.Cancel(bookingID); err != nil {
		return nil, err
	}

	booking.Status = "cancelled"
	return booking, nil
}
