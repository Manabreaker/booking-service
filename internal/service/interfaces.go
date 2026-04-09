package service

import (
	"booking-service/internal/domain"
	"context"
	"time"

	"github.com/google/uuid"
)

type BookingServiceInterface interface {
	CreateBooking(ctx context.Context, userID, slotID uuid.UUID, createConferenceLink bool) (*domain.Booking, error)
	CancelBooking(ctx context.Context, userID, bookingID uuid.UUID) (*domain.Booking, error)
	ListUserBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error)
	ListAllBookings(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error)
}

type RoomServiceInterface interface {
	Create(ctx context.Context, name string, description *string, capacity *int) (*domain.Room, error)
	GetAll(ctx context.Context) ([]domain.Room, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Room, error)
}

type ScheduleServiceInterface interface {
	CreateSchedule(ctx context.Context, roomID uuid.UUID, daysOfWeek []int, startTime, endTime string, daysAhead int) (*domain.Schedule, error)
}

type SlotServiceInterface interface {
	GetAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error)
}

type UserServiceInterface interface {
	Register(ctx context.Context, email, password, role string) (*domain.User, error)
	Login(ctx context.Context, email, password string) (string, error)
}
