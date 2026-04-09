package service

import (
	"booking-service/internal/domain"
	"booking-service/internal/repository"
	"context"
	"time"

	"github.com/google/uuid"
)

type RoomService struct {
	roomRepo repository.RoomRepository
}

func NewRoomService(roomRepo repository.RoomRepository) *RoomService {
	return &RoomService{roomRepo: roomRepo}
}

func (s *RoomService) Create(ctx context.Context, name string, description *string, capacity *int) (*domain.Room, error) {
	if capacity != nil && *capacity < 0 {
		return nil, ErrInvalidCapacity
	}

	now := time.Now().UTC()
	room := &domain.Room{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		Capacity:    capacity,
		CreatedAt:   &now,
	}
	if err := s.roomRepo.Create(ctx, *room); err != nil {
		return nil, err
	}
	return room, nil
}

func (s *RoomService) GetAll(ctx context.Context) ([]domain.Room, error) {
	return s.roomRepo.GetAll(ctx)
}

func (s *RoomService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Room, error) {
	return s.roomRepo.Get(ctx, id)
}
