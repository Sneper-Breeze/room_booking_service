package repository

import (
	"room-booking/internal/model"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type ScheduleRepository struct {
	db *sqlx.DB
}

func NewScheduleRepository(db *sqlx.DB) *ScheduleRepository {
	return &ScheduleRepository{db: db}
}

func (r *ScheduleRepository) Create(schedule *model.Schedule) error {
	query := `INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time) VALUES ($1, $2, $3, $4, $5)`
	days := make([]int64, len(schedule.DaysOfWeek))
	for i, d := range schedule.DaysOfWeek {
		days[i] = int64(d)
	}
	_, err := r.db.Exec(query, schedule.ID, schedule.RoomID, pq.Array(days), schedule.StartTime, schedule.EndTime)
	return err
}

func (r *ScheduleRepository) GetByRoomID(roomID uuid.UUID) (*model.Schedule, error) {
	var schedule model.ScheduleDB
	query := `SELECT id, room_id, days_of_week, start_time, end_time, created_at FROM schedules WHERE room_id = $1`
	err := r.db.Get(&schedule, query, roomID)
	if err != nil {
		return nil, err
	}

	return schedule.ToSchedule(), nil
}

func (r *ScheduleRepository) ExistsByRoomID(roomID uuid.UUID) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM schedules WHERE room_id = $1)`
	err := r.db.Get(&exists, query, roomID)
	return exists, err
}
