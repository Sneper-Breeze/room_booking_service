package model_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"room-booking/internal/model"
)

func TestScheduleDB_ToSchedule(t *testing.T) {
	id := uuid.New()
	roomID := uuid.New()
	createdAt := time.Now()

	db := &model.ScheduleDB{
		ID:         id,
		RoomID:     roomID,
		DaysOfWeek: pq.Int64Array{1, 2, 3, 4, 5},
		StartTime:  "09:00:00",
		EndTime:    "18:00:00",
		CreatedAt:  createdAt,
	}

	schedule := db.ToSchedule()

	if schedule.ID != id {
		t.Errorf("ToSchedule() ID = %v, want %v", schedule.ID, id)
	}

	if schedule.RoomID != roomID {
		t.Errorf("ToSchedule() RoomID = %v, want %v", schedule.RoomID, roomID)
	}

	if len(schedule.DaysOfWeek) != 5 {
		t.Errorf("ToSchedule() DaysOfWeek length = %d, want 5", len(schedule.DaysOfWeek))
	}

	expectedDays := []int{1, 2, 3, 4, 5}
	for i, d := range schedule.DaysOfWeek {
		if d != expectedDays[i] {
			t.Errorf("ToSchedule() DaysOfWeek[%d] = %d, want %d", i, d, expectedDays[i])
		}
	}
}

func TestScheduleDB_ToSchedule_EmptyDays(t *testing.T) {
	db := &model.ScheduleDB{
		ID:         uuid.New(),
		RoomID:     uuid.New(),
		DaysOfWeek: pq.Int64Array{},
		StartTime:  "09:00",
		EndTime:    "18:00",
		CreatedAt:  time.Now(),
	}

	schedule := db.ToSchedule()

	if len(schedule.DaysOfWeek) != 0 {
		t.Errorf("ToSchedule() DaysOfWeek length = %d, want 0", len(schedule.DaysOfWeek))
	}
}

func TestScheduleDB_ToSchedule_SingleDay(t *testing.T) {
	db := &model.ScheduleDB{
		ID:         uuid.New(),
		RoomID:     uuid.New(),
		DaysOfWeek: pq.Int64Array{7},
		StartTime:  "09:00",
		EndTime:    "18:00",
		CreatedAt:  time.Now(),
	}

	schedule := db.ToSchedule()

	if len(schedule.DaysOfWeek) != 1 {
		t.Errorf("ToSchedule() DaysOfWeek length = %d, want 1", len(schedule.DaysOfWeek))
	}

	if schedule.DaysOfWeek[0] != 7 {
		t.Errorf("ToSchedule() DaysOfWeek[0] = %d, want 7", schedule.DaysOfWeek[0])
	}
}
