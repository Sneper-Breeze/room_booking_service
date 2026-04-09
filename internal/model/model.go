package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type User struct {
	ID           uuid.UUID  `db:"id" json:"id"`
	Email        string     `db:"email" json:"email"`
	PasswordHash *string    `db:"password_hash" json:"-"`
	Role         string     `db:"role" json:"role"`
	CreatedAt    time.Time  `db:"created_at" json:"createdAt"`
}

type Room struct {
	ID          uuid.UUID `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	Description *string   `db:"description" json:"description"`
	Capacity    *int      `db:"capacity" json:"capacity"`
	CreatedAt   time.Time `db:"created_at" json:"createdAt"`
}

type Schedule struct {
	ID         uuid.UUID  `db:"id" json:"id"`
	RoomID     uuid.UUID  `db:"room_id" json:"roomId"`
	DaysOfWeek []int      `db:"days_of_week" json:"daysOfWeek"`
	StartTime  string     `db:"start_time" json:"startTime"`
	EndTime    string     `db:"end_time" json:"endTime"`
	CreatedAt  time.Time  `db:"created_at" json:"createdAt"`
}

type ScheduleDB struct {
	ID         uuid.UUID       `db:"id"`
	RoomID     uuid.UUID       `db:"room_id"`
	DaysOfWeek pq.Int64Array   `db:"days_of_week"`
	StartTime  string          `db:"start_time"`
	EndTime    string          `db:"end_time"`
	CreatedAt  time.Time       `db:"created_at"`
}

func (s *ScheduleDB) ToSchedule() *Schedule {
	days := make([]int, len(s.DaysOfWeek))
	for i, d := range s.DaysOfWeek {
		days[i] = int(d)
	}
	return &Schedule{
		ID:         s.ID,
		RoomID:     s.RoomID,
		DaysOfWeek: days,
		StartTime:  s.StartTime,
		EndTime:    s.EndTime,
		CreatedAt:  s.CreatedAt,
	}
}

type Slot struct {
	ID        uuid.UUID `db:"id" json:"id"`
	RoomID    uuid.UUID `db:"room_id" json:"roomId"`
	StartTime time.Time `db:"start_time" json:"start"`
	EndTime   time.Time `db:"end_time" json:"end"`
}

type Booking struct {
	ID             uuid.UUID  `db:"id" json:"id"`
	SlotID         uuid.UUID  `db:"slot_id" json:"slotId"`
	UserID         uuid.UUID  `db:"user_id" json:"userId"`
	Status         string     `db:"status" json:"status"`
	ConferenceLink *string    `db:"conference_link" json:"conferenceLink"`
	CreatedAt      time.Time  `db:"created_at" json:"createdAt"`
}
