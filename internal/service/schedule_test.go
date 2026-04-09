package service

import (
	"booking-service/internal/domain"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockScheduleRepository struct {
	mock.Mock
}

func (m *MockScheduleRepository) Create(ctx context.Context, schedule *domain.Schedule) error {
	args := m.Called(ctx, schedule)
	return args.Error(0)
}

func (m *MockScheduleRepository) GetByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedule, error) {
	args := m.Called(ctx, roomID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Schedule), args.Error(1)
}

func TestScheduleService_CreateSchedule(t *testing.T) {
	ctx := context.Background()
	roomID := uuid.New()
	daysOfWeek := []int{1, 2, 3, 4, 5}
	startTime := "09:00"
	endTime := "18:00"
	daysAhead := 14

	room := &domain.Room{ID: roomID, Name: "Тестовая комната"}
	schedule := &domain.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
		CreatedAt:  time.Now().UTC(),
	}

	t.Run("успешное создание расписания и слотов", func(t *testing.T) {
		mockRoomRepo := new(MockRoomRepository)
		mockScheduleRepo := new(MockScheduleRepository)
		mockSlotRepo := new(MockSlotRepository)

		mockRoomRepo.On("Get", ctx, roomID).Return(room, nil)
		mockScheduleRepo.On("GetByRoomID", ctx, roomID).Return(nil, nil)
		mockScheduleRepo.On("Create", ctx, mock.AnythingOfType("*domain.Schedule")).Return(nil)
		mockSlotRepo.On("CreateBatch", ctx, mock.AnythingOfType("[]domain.Slot")).Return(nil)

		roomService := NewRoomService(mockRoomRepo)
		svc := NewScheduleService(roomService, mockScheduleRepo, mockSlotRepo)

		result, err := svc.CreateSchedule(ctx, roomID, daysOfWeek, startTime, endTime, daysAhead)

		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, roomID, result.RoomID)
		assert.Equal(t, daysOfWeek, result.DaysOfWeek)
		assert.Equal(t, startTime, result.StartTime)
		assert.Equal(t, endTime, result.EndTime)

		mockRoomRepo.AssertExpectations(t)
		mockScheduleRepo.AssertExpectations(t)
		mockSlotRepo.AssertExpectations(t)
	})

	t.Run("комната не найдена", func(t *testing.T) {
		mockRoomRepo := new(MockRoomRepository)
		mockScheduleRepo := new(MockScheduleRepository)
		mockSlotRepo := new(MockSlotRepository)

		mockRoomRepo.On("Get", ctx, roomID).Return(nil, nil)

		roomService := NewRoomService(mockRoomRepo)
		svc := NewScheduleService(roomService, mockScheduleRepo, mockSlotRepo)

		result, err := svc.CreateSchedule(ctx, roomID, daysOfWeek, startTime, endTime, daysAhead)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.ErrorIs(t, err, ErrRoomNotFound)

		mockRoomRepo.AssertExpectations(t)
		mockScheduleRepo.AssertNotCalled(t, "GetByRoomID")
		mockSlotRepo.AssertNotCalled(t, "CreateBatch")
	})

	t.Run("ошибка при получении комнаты", func(t *testing.T) {
		mockRoomRepo := new(MockRoomRepository)
		mockScheduleRepo := new(MockScheduleRepository)
		mockSlotRepo := new(MockSlotRepository)
		dbErr := errors.New("db error")

		mockRoomRepo.On("Get", ctx, roomID).Return(nil, dbErr)

		roomService := NewRoomService(mockRoomRepo)
		svc := NewScheduleService(roomService, mockScheduleRepo, mockSlotRepo)

		result, err := svc.CreateSchedule(ctx, roomID, daysOfWeek, startTime, endTime, daysAhead)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("некорректные дни недели", func(t *testing.T) {
		mockRoomRepo := new(MockRoomRepository)
		mockScheduleRepo := new(MockScheduleRepository)
		mockSlotRepo := new(MockSlotRepository)

		mockRoomRepo.On("Get", ctx, roomID).Return(room, nil)

		roomService := NewRoomService(mockRoomRepo)
		svc := NewScheduleService(roomService, mockScheduleRepo, mockSlotRepo)

		invalidDays := []int{0, 8}
		result, err := svc.CreateSchedule(ctx, roomID, invalidDays, startTime, endTime, daysAhead)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.ErrorIs(t, err, ErrInvalidDaysOfWeek)

		mockRoomRepo.AssertExpectations(t)
		mockScheduleRepo.AssertNotCalled(t, "GetByRoomID")
		mockSlotRepo.AssertNotCalled(t, "CreateBatch")
	})

	t.Run("расписание уже существует", func(t *testing.T) {
		mockRoomRepo := new(MockRoomRepository)
		mockScheduleRepo := new(MockScheduleRepository)
		mockSlotRepo := new(MockSlotRepository)

		mockRoomRepo.On("Get", ctx, roomID).Return(room, nil)
		mockScheduleRepo.On("GetByRoomID", ctx, roomID).Return(schedule, nil)

		roomService := NewRoomService(mockRoomRepo)
		svc := NewScheduleService(roomService, mockScheduleRepo, mockSlotRepo)

		result, err := svc.CreateSchedule(ctx, roomID, daysOfWeek, startTime, endTime, daysAhead)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.ErrorIs(t, err, ErrScheduleAlreadyExists)
	})

	t.Run("ошибка при сохранении расписания", func(t *testing.T) {
		mockRoomRepo := new(MockRoomRepository)
		mockScheduleRepo := new(MockScheduleRepository)
		mockSlotRepo := new(MockSlotRepository)
		dbErr := errors.New("insert error")

		mockRoomRepo.On("Get", ctx, roomID).Return(room, nil)
		mockScheduleRepo.On("GetByRoomID", ctx, roomID).Return(nil, nil)
		mockScheduleRepo.On("Create", ctx, mock.AnythingOfType("*domain.Schedule")).Return(dbErr)

		roomService := NewRoomService(mockRoomRepo)
		svc := NewScheduleService(roomService, mockScheduleRepo, mockSlotRepo)

		result, err := svc.CreateSchedule(ctx, roomID, daysOfWeek, startTime, endTime, daysAhead)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.ErrorIs(t, err, dbErr)
		mockSlotRepo.AssertNotCalled(t, "CreateBatch")
	})

	t.Run("ошибка при сохранении слотов", func(t *testing.T) {
		mockRoomRepo := new(MockRoomRepository)
		mockScheduleRepo := new(MockScheduleRepository)
		mockSlotRepo := new(MockSlotRepository)
		dbErr := errors.New("insert slots error")

		mockRoomRepo.On("Get", ctx, roomID).Return(room, nil)
		mockScheduleRepo.On("GetByRoomID", ctx, roomID).Return(nil, nil)
		mockScheduleRepo.On("Create", ctx, mock.AnythingOfType("*domain.Schedule")).Return(nil)
		mockSlotRepo.On("CreateBatch", ctx, mock.AnythingOfType("[]domain.Slot")).Return(dbErr)

		roomService := NewRoomService(mockRoomRepo)
		svc := NewScheduleService(roomService, mockScheduleRepo, mockSlotRepo)

		result, err := svc.CreateSchedule(ctx, roomID, daysOfWeek, startTime, endTime, daysAhead)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.ErrorIs(t, err, dbErr)
	})
}
