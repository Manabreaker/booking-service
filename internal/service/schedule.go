package service

import (
	"booking-service/internal/domain"
	"booking-service/internal/repository"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
)

type ScheduleService struct {
	roomService  *RoomService
	scheduleRepo repository.ScheduleRepository
	slotRepo     repository.SlotRepository
}

func NewScheduleService(
	roomService *RoomService,
	scheduleRepo repository.ScheduleRepository,
	slotRepo repository.SlotRepository,
) *ScheduleService {
	return &ScheduleService{
		roomService:  roomService,
		scheduleRepo: scheduleRepo,
		slotRepo:     slotRepo,
	}
}

func (s *ScheduleService) CreateSchedule(
	ctx context.Context,
	roomID uuid.UUID,
	daysOfWeek []int,
	startTime string,
	endTime string,
	daysAhead int,
) (*domain.Schedule, error) {
	room, err := s.roomService.GetByID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to find room: %w", err)
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}

	for _, d := range daysOfWeek {
		if d < 1 || d > 7 {
			return nil, ErrInvalidDaysOfWeek
		}
	}

	existingSchedule, err := s.scheduleRepo.GetByRoomID(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing schedule: %w", err)
	}
	if existingSchedule != nil {
		return nil, ErrScheduleAlreadyExists
	}

	schedule := &domain.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
		CreatedAt:  time.Now().UTC(),
	}

	slots, err := generateSlots(schedule, daysAhead)
	if err != nil {
		return nil, fmt.Errorf("failed to generate slots: %w", err)
	}

	if err := s.scheduleRepo.Create(ctx, schedule); err != nil {
		return nil, fmt.Errorf("failed to create schedule: %w", err)
	}

	if err := s.slotRepo.CreateBatch(ctx, slots); err != nil {
		return nil, fmt.Errorf("failed to create slots: %w", err)
	}

	return schedule, nil
}

func generateSlots(schedule *domain.Schedule, periodDays int) ([]domain.Slot, error) {
	now := time.Now().UTC()
	endDate := now.AddDate(0, 0, periodDays)

	startTime, err := time.Parse("15:04", schedule.StartTime)
	if err != nil {
		return nil, fmt.Errorf("invalid start_time format: %w", err)
	}
	endTime, err := time.Parse("15:04", schedule.EndTime)
	if err != nil {
		return nil, fmt.Errorf("invalid end_time format: %w", err)
	}

	var slots []domain.Slot
	for d := now; d.Before(endDate); d = d.AddDate(0, 0, 1) {
		/*
			Преобразование:
				0 (Вс), 1 (Пн), 2 (Вт), 3 (Ср), 4 (Чт), 5 (Пт), 6 (Сб)
			в
				1 (Пн), 2 (Вт), 3 (Ср), 4 (Чт), 5 (Пт), 6 (Сб), 7 (Вс)
		*/
		dayOfWeek := int(d.Weekday())
		if dayOfWeek == 0 {
			dayOfWeek = 7
		}

		if !slices.Contains(schedule.DaysOfWeek, dayOfWeek) {
			continue
		}

		dayStart := time.Date(d.Year(), d.Month(), d.Day(), startTime.Hour(), startTime.Minute(), 0, 0, time.UTC)
		dayEnd := time.Date(d.Year(), d.Month(), d.Day(), endTime.Hour(), endTime.Minute(), 0, 0, time.UTC)

		for slotStart := dayStart; slotStart.Before(dayEnd); slotStart = slotStart.Add(30 * time.Minute) {
			slotEnd := slotStart.Add(30 * time.Minute)
			if slotEnd.After(dayEnd) {
				break
			}

			slots = append(slots, domain.Slot{
				ID:        uuid.New(),
				RoomID:    schedule.RoomID,
				StartTime: slotStart,
				EndTime:   slotEnd,
			})
		}
	}

	return slots, nil
}
