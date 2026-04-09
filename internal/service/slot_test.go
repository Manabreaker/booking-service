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

type MockSlotRepository struct {
	mock.Mock
}

func (m *MockSlotRepository) CreateBatch(ctx context.Context, slots []domain.Slot) error {
	args := m.Called(ctx, slots)
	return args.Error(0)
}

func (m *MockSlotRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Slot, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Slot), args.Error(1)
}

func (m *MockSlotRepository) GetAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
	args := m.Called(ctx, roomID, date)
	return args.Get(0).([]domain.Slot), args.Error(1)
}

func createTestSlot(id, roomID uuid.UUID, start, end time.Time) *domain.Slot {
	return &domain.Slot{
		ID:        id,
		RoomID:    roomID,
		StartTime: start,
		EndTime:   end,
	}
}

func TestSlotService_GetAvailable(t *testing.T) {
	ctx := context.Background()
	roomID := uuid.New()
	date := time.Now().UTC()

	room := &domain.Room{ID: roomID, Name: "Test Room"}
	expectedSlots := []domain.Slot{
		{ID: uuid.New(), RoomID: roomID, StartTime: date.Add(9 * time.Hour), EndTime: date.Add(9*time.Hour + 30*time.Minute)},
		{ID: uuid.New(), RoomID: roomID, StartTime: date.Add(10 * time.Hour), EndTime: date.Add(10*time.Hour + 30*time.Minute)},
	}

	t.Run("успешное получение слотов", func(t *testing.T) {
		mockRoomRepo := new(MockRoomRepository)
		mockSlotRepo := new(MockSlotRepository)

		mockRoomRepo.On("Get", ctx, roomID).Return(room, nil)
		mockSlotRepo.On("GetAvailable", ctx, roomID, date).Return(expectedSlots, nil)

		roomService := NewRoomService(mockRoomRepo)
		slotService := NewSlotService(roomService, mockSlotRepo)

		slots, err := slotService.GetAvailable(ctx, roomID, date)

		require.NoError(t, err)
		assert.Equal(t, expectedSlots, slots)
		mockRoomRepo.AssertExpectations(t)
		mockSlotRepo.AssertExpectations(t)
	})

	t.Run("комната не найдена", func(t *testing.T) {
		mockRoomRepo := new(MockRoomRepository)
		mockSlotRepo := new(MockSlotRepository)

		mockRoomRepo.On("Get", ctx, roomID).Return(nil, nil)

		roomService := NewRoomService(mockRoomRepo)
		slotService := NewSlotService(roomService, mockSlotRepo)

		slots, err := slotService.GetAvailable(ctx, roomID, date)

		assert.Error(t, err)
		assert.Nil(t, slots)
		assert.ErrorIs(t, err, ErrRoomNotFound)
		mockRoomRepo.AssertExpectations(t)
		mockSlotRepo.AssertNotCalled(t, "GetAvailable")
	})

	t.Run("ошибка при получении комнаты", func(t *testing.T) {
		mockRoomRepo := new(MockRoomRepository)
		mockSlotRepo := new(MockSlotRepository)
		dbErr := errors.New("db error")
		mockRoomRepo.On("Get", ctx, roomID).Return(nil, dbErr)

		roomService := NewRoomService(mockRoomRepo)
		slotService := NewSlotService(roomService, mockSlotRepo)

		slots, err := slotService.GetAvailable(ctx, roomID, date)

		assert.Error(t, err)
		assert.Nil(t, slots)
		assert.ErrorIs(t, err, dbErr)
		mockRoomRepo.AssertExpectations(t)
		mockSlotRepo.AssertNotCalled(t, "GetAvailable")
	})
}
