package service

import (
	"booking-service/internal/domain"
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockBookingRepository struct {
	mock.Mock
}

func (m *MockBookingRepository) Create(ctx context.Context, booking *domain.Booking) error {
	args := m.Called(ctx, booking)
	return args.Error(0)
}

func (m *MockBookingRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Booking), args.Error(1)
}

func (m *MockBookingRepository) GetAll(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error) {
	args := m.Called(ctx, page, pageSize)
	return args.Get(0).([]domain.Booking), args.Int(1), args.Error(2)
}

func (m *MockBookingRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]domain.Booking), args.Error(1)
}

func (m *MockBookingRepository) IsSlotBooked(ctx context.Context, slotID uuid.UUID) (bool, error) {
	args := m.Called(ctx, slotID)
	return args.Bool(0), args.Error(1)
}

func (m *MockBookingRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BookingStatus) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func TestBookingService_CreateBooking(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	slotID := uuid.New()

	now := time.Now().UTC()
	futureSlotStart := now.Add(1 * time.Hour)
	futureSlot := createTestSlot(slotID, uuid.New(), futureSlotStart, futureSlotStart.Add(30*time.Minute))
	pastSlotStart := now.Add(-1 * time.Hour)
	pastSlot := createTestSlot(slotID, uuid.New(), pastSlotStart, pastSlotStart.Add(30*time.Minute))

	t.Run("успешное создание брони", func(t *testing.T) {
		mockSlot := new(MockSlotRepository)
		mockBooking := new(MockBookingRepository)

		mockSlot.On("Get", ctx, slotID).Return(futureSlot, nil)
		mockBooking.On("IsSlotBooked", ctx, slotID).Return(false, nil)
		mockBooking.On("Create", ctx, mock.AnythingOfType("*domain.Booking")).Return(nil)

		svc := NewBookingService(mockSlot, mockBooking)
		booking, err := svc.CreateBooking(ctx, userID, slotID, false)

		require.NoError(t, err)
		assert.NotNil(t, booking)
		assert.Equal(t, userID, booking.UserID)
		assert.Equal(t, slotID, booking.SlotID)
		assert.Equal(t, domain.BookingStatusActive, booking.Status)
		assert.Nil(t, booking.ConferenceLink)

		mockSlot.AssertExpectations(t)
		mockBooking.AssertExpectations(t)
	})

	t.Run("слот не найден", func(t *testing.T) {
		mockSlot := new(MockSlotRepository)
		mockBooking := new(MockBookingRepository)

		mockSlot.On("Get", ctx, slotID).Return(nil, nil)

		svc := NewBookingService(mockSlot, mockBooking)
		booking, err := svc.CreateBooking(ctx, userID, slotID, false)

		assert.Error(t, err)
		assert.Nil(t, booking)
		assert.ErrorIs(t, err, ErrSlotNotFound)
		mockSlot.AssertExpectations(t)
		mockBooking.AssertNotCalled(t, "IsSlotBooked")
	})

	t.Run("слот в прошлом", func(t *testing.T) {
		mockSlot := new(MockSlotRepository)
		mockBooking := new(MockBookingRepository)

		mockSlot.On("Get", ctx, slotID).Return(pastSlot, nil)

		svc := NewBookingService(mockSlot, mockBooking)
		booking, err := svc.CreateBooking(ctx, userID, slotID, false)

		assert.Error(t, err)
		assert.Nil(t, booking)
		assert.ErrorIs(t, err, ErrSlotInPast)
		mockSlot.AssertExpectations(t)
		mockBooking.AssertNotCalled(t, "IsSlotBooked")
	})

	t.Run("слот уже забронирован", func(t *testing.T) {
		mockSlot := new(MockSlotRepository)
		mockBooking := new(MockBookingRepository)

		mockSlot.On("Get", ctx, slotID).Return(futureSlot, nil)
		mockBooking.On("IsSlotBooked", ctx, slotID).Return(true, nil)

		svc := NewBookingService(mockSlot, mockBooking)
		booking, err := svc.CreateBooking(ctx, userID, slotID, false)

		assert.Error(t, err)
		assert.Nil(t, booking)
		assert.ErrorIs(t, err, ErrSlotAlreadyBooked)
		mockSlot.AssertExpectations(t)
		mockBooking.AssertExpectations(t)
	})

	t.Run("создание брони со ссылкой на конференцию", func(t *testing.T) {
		mockSlot := new(MockSlotRepository)
		mockBooking := new(MockBookingRepository)

		mockSlot.On("Get", ctx, slotID).Return(futureSlot, nil)
		mockBooking.On("IsSlotBooked", ctx, slotID).Return(false, nil)
		mockBooking.On("Create", ctx, mock.AnythingOfType("*domain.Booking")).Run(func(args mock.Arguments) {
			booking := args.Get(1).(*domain.Booking)
			assert.NotNil(t, booking.ConferenceLink)
		}).Return(nil)

		svc := NewBookingService(mockSlot, mockBooking)
		booking, err := svc.CreateBooking(ctx, userID, slotID, true)

		require.NoError(t, err)
		assert.NotNil(t, booking.ConferenceLink)
		assert.Contains(t, *booking.ConferenceLink, "https://meet.example.com/")
		mockSlot.AssertExpectations(t)
		mockBooking.AssertExpectations(t)
	})
}

func TestBookingService_CancelBooking(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	otherUserID := uuid.New()
	bookingID := uuid.New()

	activeBooking := &domain.Booking{
		ID:     bookingID,
		UserID: userID,
		Status: domain.BookingStatusActive,
	}
	cancelledBooking := &domain.Booking{
		ID:     bookingID,
		UserID: userID,
		Status: domain.BookingStatusCancelled,
	}

	t.Run("успешная отмена", func(t *testing.T) {
		mockSlot := new(MockSlotRepository)
		mockBooking := new(MockBookingRepository)

		mockBooking.On("Get", ctx, bookingID).Return(activeBooking, nil)
		mockBooking.On("UpdateStatus", ctx, bookingID, domain.BookingStatusCancelled).Return(nil)

		svc := NewBookingService(mockSlot, mockBooking)
		updated, err := svc.CancelBooking(ctx, userID, bookingID)

		require.NoError(t, err)
		assert.Equal(t, domain.BookingStatusCancelled, updated.Status)
		mockBooking.AssertExpectations(t)
	})

	t.Run("бронь уже отменена (идемпотентность)", func(t *testing.T) {
		mockSlot := new(MockSlotRepository)
		mockBooking := new(MockBookingRepository)

		mockBooking.On("Get", ctx, bookingID).Return(cancelledBooking, nil)

		svc := NewBookingService(mockSlot, mockBooking)
		updated, err := svc.CancelBooking(ctx, userID, bookingID)

		require.NoError(t, err)
		assert.Equal(t, domain.BookingStatusCancelled, updated.Status)
		mockBooking.AssertNotCalled(t, "UpdateStatus")
	})

	t.Run("бронь не найдена", func(t *testing.T) {
		mockSlot := new(MockSlotRepository)
		mockBooking := new(MockBookingRepository)

		mockBooking.On("Get", ctx, bookingID).Return(nil, nil)

		svc := NewBookingService(mockSlot, mockBooking)
		updated, err := svc.CancelBooking(ctx, userID, bookingID)

		assert.Error(t, err)
		assert.Nil(t, updated)
		assert.ErrorIs(t, err, ErrBookingNotFound)
	})

	t.Run("попытка отменить чужую бронь", func(t *testing.T) {
		mockSlot := new(MockSlotRepository)
		mockBooking := new(MockBookingRepository)

		mockBooking.On("Get", ctx, bookingID).Return(activeBooking, nil)

		svc := NewBookingService(mockSlot, mockBooking)
		updated, err := svc.CancelBooking(ctx, otherUserID, bookingID)

		assert.Error(t, err)
		assert.Nil(t, updated)
		assert.ErrorIs(t, err, ErrForbidden)
		mockBooking.AssertNotCalled(t, "UpdateStatus")
	})
}

func TestBookingService_ListUserBookings(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	expectedBookings := []domain.Booking{
		{ID: uuid.New(), UserID: userID, Status: domain.BookingStatusActive},
		{ID: uuid.New(), UserID: userID, Status: domain.BookingStatusActive},
	}

	t.Run("успешное получение", func(t *testing.T) {
		mockSlot := new(MockSlotRepository)
		mockBooking := new(MockBookingRepository)

		mockBooking.On("GetByUserID", ctx, userID).Return(expectedBookings, nil)

		svc := NewBookingService(mockSlot, mockBooking)
		bookings, err := svc.ListUserBookings(ctx, userID)

		require.NoError(t, err)
		assert.Equal(t, expectedBookings, bookings)
		mockBooking.AssertExpectations(t)
	})
}

func TestBookingService_ListAllBookings(t *testing.T) {
	ctx := context.Background()
	page := 1
	pageSize := 20
	expectedBookings := []domain.Booking{
		{ID: uuid.New()},
		{ID: uuid.New()},
	}
	total := 2

	t.Run("успешное получение с нормализацией", func(t *testing.T) {
		mockSlot := new(MockSlotRepository)
		mockBooking := new(MockBookingRepository)

		mockBooking.On("GetAll", ctx, page, pageSize).Return(expectedBookings, total, nil)

		svc := NewBookingService(mockSlot, mockBooking)
		bookings, count, err := svc.ListAllBookings(ctx, page, pageSize)

		require.NoError(t, err)
		assert.Equal(t, expectedBookings, bookings)
		assert.Equal(t, total, count)
		mockBooking.AssertExpectations(t)
	})

	t.Run("нормализация page < 1", func(t *testing.T) {
		mockSlot := new(MockSlotRepository)
		mockBooking := new(MockBookingRepository)

		mockBooking.On("GetAll", ctx, 1, pageSize).Return(expectedBookings, total, nil)

		svc := NewBookingService(mockSlot, mockBooking)
		bookings, count, err := svc.ListAllBookings(ctx, -1, pageSize)

		require.NoError(t, err)
		assert.Equal(t, expectedBookings, bookings)
		assert.Equal(t, total, count)
		mockBooking.AssertExpectations(t)
	})

	t.Run("нормализация pageSize < 20", func(t *testing.T) {
		mockSlot := new(MockSlotRepository)
		mockBooking := new(MockBookingRepository)

		mockBooking.On("GetAll", ctx, page, 20).Return(expectedBookings, total, nil)

		svc := NewBookingService(mockSlot, mockBooking)
		bookings, count, err := svc.ListAllBookings(ctx, page, 1)

		require.NoError(t, err)
		assert.Equal(t, expectedBookings, bookings)
		assert.Equal(t, total, count)
		mockBooking.AssertExpectations(t)
	})
}
