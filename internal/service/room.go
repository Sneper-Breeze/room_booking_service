package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"room-booking/internal/model"
	"room-booking/internal/repository"
)

var ErrRoomNotFound = errors.New("room not found")

type RoomService struct {
	repo *repository.RoomRepository
}

func NewRoomService(db *sqlx.DB) *RoomService {
	return &RoomService{repo: repository.NewRoomRepository(db)}
}

func (s *RoomService) Create(name string, description *string, capacity *int) (*model.Room, error) {
	if name == "" {
		return nil, errors.New("name is required")
	}

	room := &model.Room{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		Capacity:    capacity,
	}

	if err := s.repo.Create(room); err != nil {
		return nil, err
	}

	return room, nil
}

func (s *RoomService) List() ([]model.Room, error) {
	return s.repo.List()
}

func (s *RoomService) GetByID(id uuid.UUID) (*model.Room, error) {
	room, err := s.repo.GetByID(id)
	if err != nil {
		return nil, ErrRoomNotFound
	}
	return room, nil
}
