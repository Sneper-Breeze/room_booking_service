package repository

import (
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"room-booking/internal/model"
)

type RoomRepository struct {
	db *sqlx.DB
}

func NewRoomRepository(db *sqlx.DB) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r *RoomRepository) Create(room *model.Room) error {
	query := `INSERT INTO rooms (id, name, description, capacity) VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(query, room.ID, room.Name, room.Description, room.Capacity)
	return err
}

func (r *RoomRepository) GetByID(id uuid.UUID) (*model.Room, error) {
	var room model.Room
	query := `SELECT id, name, description, capacity, created_at FROM rooms WHERE id = $1`
	err := r.db.Get(&room, query, id)
	if err != nil {
		return nil, err
	}
	return &room, nil
}

func (r *RoomRepository) List() ([]model.Room, error) {
	var rooms []model.Room
	query := `SELECT id, name, description, capacity, created_at FROM rooms ORDER BY created_at`
	err := r.db.Select(&rooms, query)
	if err != nil {
		return nil, err
	}
	return rooms, nil
}
