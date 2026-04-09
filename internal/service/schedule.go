package service

import (
	"errors"

	"room-booking/internal/model"
	"room-booking/internal/repository"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

var (
	ErrScheduleExists    = errors.New("schedule for this room already exists")
	ErrInvalidDaysOfWeek = errors.New("daysOfWeek values must be between 1 and 7")
	ErrTimeRequired      = errors.New("startTime and endTime are required")
	ErrScheduleNotFound  = errors.New("schedule for this room is not found")
)

type ScheduleService struct {
	repo     *repository.ScheduleRepository
	roomRepo *repository.RoomRepository
}

func NewScheduleService(db *sqlx.DB) *ScheduleService {
	return &ScheduleService{
		repo:     repository.NewScheduleRepository(db),
		roomRepo: repository.NewRoomRepository(db),
	}
}

func (s *ScheduleService) Create(roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (*model.Schedule, error) {
	_, err := s.roomRepo.GetByID(roomID)
	if err != nil {
		return nil, ErrRoomNotFound
	}

	exists, _ := s.repo.ExistsByRoomID(roomID)
	if exists {
		return nil, ErrScheduleExists
	}

	if len(daysOfWeek) == 0 {
		return nil, errors.New("daysOfWeek is required")
	}

	for _, d := range daysOfWeek {
		if d < 1 || d > 7 {
			return nil, ErrInvalidDaysOfWeek
		}
	}

	if startTime == "" || endTime == "" {
		return nil, ErrTimeRequired
	}

	schedule := &model.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
	}

	if err := s.repo.Create(schedule); err != nil {
		return nil, err
	}

	return schedule, nil
}

func (s *ScheduleService) GetByRoomID(roomID uuid.UUID) (*model.Schedule, error) {
	exists, _ := s.repo.ExistsByRoomID(roomID)
	if !exists {
		return nil, ErrScheduleNotFound
	}
	return s.repo.GetByRoomID(roomID)
}
