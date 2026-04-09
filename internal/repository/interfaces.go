package repository

import (
	"booking-service/internal/domain"
	"context"
	"time"

	"github.com/google/uuid"
)

type BookingRepository interface {
	Create(ctx context.Context, booking *domain.Booking) error
	Get(ctx context.Context, id uuid.UUID) (*domain.Booking, error)
	GetAll(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error)
	IsSlotBooked(ctx context.Context, slotID uuid.UUID) (bool, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BookingStatus) error
}

type RoomRepository interface {
	Create(ctx context.Context, room domain.Room) error
	Get(ctx context.Context, id uuid.UUID) (*domain.Room, error)
	GetAll(ctx context.Context) ([]domain.Room, error)
}

type ScheduleRepository interface {
	Create(ctx context.Context, schedule *domain.Schedule) error
	GetByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedule, error)
}

type SlotRepository interface {
	CreateBatch(ctx context.Context, slots []domain.Slot) error
	Get(ctx context.Context, id uuid.UUID) (*domain.Slot, error)
	GetAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error)
}

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
}
