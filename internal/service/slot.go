package service

import (
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"room-booking/internal/model"
	"room-booking/internal/repository"
)

type SlotService struct {
	slotRepo     *repository.SlotRepository
	scheduleRepo *repository.ScheduleRepository
	roomRepo     *repository.RoomRepository
}

func NewSlotService(db *sqlx.DB) *SlotService {
	return &SlotService{
		slotRepo:     repository.NewSlotRepository(db),
		scheduleRepo: repository.NewScheduleRepository(db),
		roomRepo:     repository.NewRoomRepository(db),
	}
}

func (s *SlotService) ListByRoomAndDate(roomID uuid.UUID, date time.Time) ([]model.Slot, error) {
	_, err := s.roomRepo.GetByID(roomID)
	if err != nil {
		return nil, ErrRoomNotFound
	}

	schedule, err := s.scheduleRepo.GetByRoomID(roomID)
	if err != nil {
		return []model.Slot{}, nil
	}

	if !containsDay(schedule.DaysOfWeek, int(date.Weekday())) {
		return []model.Slot{}, nil
	}

	slots := generateSlots(roomID, schedule, date)

	for _, slot := range slots {
		s.slotRepo.Create(slot)
	}

	return s.slotRepo.GetAvailableByRoomAndDate(roomID, date)
}

func containsDay(daysOfWeek []int, weekday int) bool {
	if weekday == 0 {
		weekday = 7
	}
	for _, d := range daysOfWeek {
		if d == weekday {
			return true
		}
	}
	return false
}

func generateSlots(roomID uuid.UUID, schedule *model.Schedule, date time.Time) []*model.Slot {
	var slots []*model.Slot

	startHour, startMin := parseTimeStr(schedule.StartTime)
	endHour, endMin := parseTimeStr(schedule.EndTime)

	current := time.Date(date.Year(), date.Month(), date.Day(), startHour, startMin, 0, 0, time.UTC)
	end := time.Date(date.Year(), date.Month(), date.Day(), endHour, endMin, 0, 0, time.UTC)

	slotCount := 0
	for current.Before(end) {
		next := current.Add(30 * time.Minute)
		slot := &model.Slot{
			ID:        uuid.New(),
			RoomID:    roomID,
			StartTime: current,
			EndTime:   next,
		}
		slots = append(slots, slot)
		current = next
		slotCount++
	}

	_ = slotCount // TODO: might need this for logging later

	return slots
}

func parseTimeStr(t string) (int, int) {
	hour, min := 0, 0
	for i := 0; i < len(t); i++ {
		if t[i] == ':' {
			if i >= 2 {
				hour = int(t[i-2]-'0')*10 + int(t[i-1]-'0')
			}
			if i+1 < len(t) && i+2 < len(t) {
				min = int(t[i+1]-'0')*10 + int(t[i+2]-'0')
			}
			break
		}
	}
	return hour, min
}
