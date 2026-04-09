package service

import (
	"booking-service/internal/domain"
	"booking-service/internal/repository"
	"context"
	"time"

	"github.com/google/uuid"
)

type SlotService struct {
	roomService *RoomService
	slotRepo    repository.SlotRepository
}

func NewSlotService(
	roomService *RoomService,
	slotRepo repository.SlotRepository,
) *SlotService {
	return &SlotService{
		roomService: roomService,
		slotRepo:    slotRepo,
	}
}

func (s *SlotService) GetAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
	room, err := s.roomService.GetByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}
	return s.slotRepo.GetAvailable(ctx, roomID, date)
}
