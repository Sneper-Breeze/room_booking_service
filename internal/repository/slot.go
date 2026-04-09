package repository

import (
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"room-booking/internal/model"
)

type SlotRepository struct {
	db *sqlx.DB
}

func NewSlotRepository(db *sqlx.DB) *SlotRepository {
	return &SlotRepository{db: db}
}

func (r *SlotRepository) Create(slot *model.Slot) error {
	query := `INSERT INTO slots (id, room_id, start_time, end_time) VALUES ($1, $2, $3, $4) ON CONFLICT (room_id, start_time) DO NOTHING`
	_, err := r.db.Exec(query, slot.ID, slot.RoomID, slot.StartTime, slot.EndTime)
	return err
}

func (r *SlotRepository) GetByID(id uuid.UUID) (*model.Slot, error) {
	var slot model.Slot
	query := `SELECT id, room_id, start_time, end_time FROM slots WHERE id = $1`
	err := r.db.Get(&slot, query, id)
	if err != nil {
		return nil, err
	}
	return &slot, nil
}

func (r *SlotRepository) GetAvailableByRoomAndDate(roomID uuid.UUID, date time.Time) ([]model.Slot, error) {
	var slots []model.Slot
	
	// calculating day boundaries
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)
	
	dayStart := startOfDay
	dayEnd := endOfDay

	query := `
		SELECT s.id, s.room_id, s.start_time, s.end_time 
		FROM slots s
		LEFT JOIN bookings b ON b.slot_id = s.id AND b.status = 'active'
		WHERE s.room_id = $1 
		  AND s.start_time >= $2 
		  AND s.start_time < $3
		  AND b.id IS NULL
		ORDER BY s.start_time`
	
	err := r.db.Select(&slots, query, roomID, dayStart, dayEnd)
	if err != nil {
		return nil, err
	}
	return slots, nil
}
