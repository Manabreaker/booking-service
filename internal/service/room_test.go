package service

import (
	"booking-service/internal/domain"
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockRoomRepository struct {
	mock.Mock
}

func (m *MockRoomRepository) Create(ctx context.Context, room domain.Room) error {
	args := m.Called(ctx, room)
	return args.Error(0)
}

func (m *MockRoomRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Room, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Room), args.Error(1)
}

func (m *MockRoomRepository) GetAll(ctx context.Context) ([]domain.Room, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.Room), args.Error(1)
}

func TestRoomService_Create(t *testing.T) {
	ctx := context.Background()
	name := "Аудитория"
	description := "Большая комната"
	capacity := 20

	t.Run("успешное создание", func(t *testing.T) {
		mockRepo := new(MockRoomRepository)
		mockRepo.On("Create", ctx, mock.AnythingOfType("domain.Room")).Return(nil)

		svc := NewRoomService(mockRepo)
		room, err := svc.Create(ctx, name, &description, &capacity)

		require.NoError(t, err)
		assert.NotNil(t, room)
		assert.Equal(t, name, room.Name)
		assert.Equal(t, description, *room.Description)
		assert.Equal(t, capacity, *room.Capacity)
		assert.NotEqual(t, uuid.Nil, room.ID)
		assert.NotNil(t, room.CreatedAt)

		mockRepo.AssertExpectations(t)
	})

	t.Run("ошибка репозитория", func(t *testing.T) {
		mockRepo := new(MockRoomRepository)
		repoErr := errors.New("db error")
		mockRepo.On("Create", ctx, mock.AnythingOfType("domain.Room")).Return(repoErr)

		svc := NewRoomService(mockRepo)
		room, err := svc.Create(ctx, name, &description, &capacity)

		assert.Error(t, err)
		assert.Nil(t, room)
		assert.ErrorIs(t, err, repoErr)
		mockRepo.AssertExpectations(t)
	})
}

func TestRoomService_GetAll(t *testing.T) {
	ctx := context.Background()
	expectedRooms := []domain.Room{
		{ID: uuid.New(), Name: "Room 1"},
		{ID: uuid.New(), Name: "Room 2"},
	}

	t.Run("успешное получение", func(t *testing.T) {
		mockRepo := new(MockRoomRepository)
		mockRepo.On("GetAll", ctx).Return(expectedRooms, nil)

		svc := NewRoomService(mockRepo)
		rooms, err := svc.GetAll(ctx)

		require.NoError(t, err)
		assert.Equal(t, expectedRooms, rooms)
		mockRepo.AssertExpectations(t)
	})
}

func TestRoomService_GetByID(t *testing.T) {
	ctx := context.Background()
	roomID := uuid.New()
	expectedRoom := &domain.Room{ID: roomID, Name: "Комната 1"}

	t.Run("найдено", func(t *testing.T) {
		mockRepo := new(MockRoomRepository)
		mockRepo.On("Get", ctx, roomID).Return(expectedRoom, nil)

		svc := NewRoomService(mockRepo)
		room, err := svc.GetByID(ctx, roomID)

		require.NoError(t, err)
		assert.Equal(t, expectedRoom, room)
		mockRepo.AssertExpectations(t)
	})

	t.Run("не найдено", func(t *testing.T) {
		mockRepo := new(MockRoomRepository)
		mockRepo.On("Get", ctx, roomID).Return(nil, nil)

		svc := NewRoomService(mockRepo)
		room, err := svc.GetByID(ctx, roomID)

		require.NoError(t, err)
		assert.Nil(t, room)
		mockRepo.AssertExpectations(t)
	})
}
