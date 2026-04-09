package service

import (
	"booking-service/internal/domain"
	"booking-service/internal/repository"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type BookingService struct {
	slotRepo    repository.SlotRepository
	bookingRepo repository.BookingRepository
}

func NewBookingService(
	slotRepo repository.SlotRepository,
	bookingRepo repository.BookingRepository,
) *BookingService {
	return &BookingService{
		slotRepo:    slotRepo,
		bookingRepo: bookingRepo,
	}
}

func (s *BookingService) CancelBooking(ctx context.Context, userID, bookingID uuid.UUID) (*domain.Booking, error) {
	booking, err := s.bookingRepo.Get(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}
	if booking == nil {
		return nil, ErrBookingNotFound
	}

	if booking.UserID != userID {
		return nil, ErrForbidden
	}

	if booking.Status == domain.BookingStatusCancelled {
		return booking, nil
	}

	if err := s.bookingRepo.UpdateStatus(ctx, bookingID, "cancelled"); err != nil {
		return nil, fmt.Errorf("failed to cancel booking: %w", err)
	}
	booking.Status = domain.BookingStatusCancelled
	return booking, nil
}

func (s *BookingService) CreateBooking(
	ctx context.Context,
	userID, slotID uuid.UUID,
	createConferenceLink bool,
) (*domain.Booking, error) {
	slot, err := s.slotRepo.Get(ctx, slotID)
	if err != nil {
		return nil, fmt.Errorf("failed to get slot: %w", err)
	}
	if slot == nil {
		return nil, ErrSlotNotFound
	}

	if slot.StartTime.Before(time.Now().UTC()) {
		return nil, ErrSlotInPast
	}

	booked, err := s.bookingRepo.IsSlotBooked(ctx, slotID)
	if err != nil {
		return nil, fmt.Errorf("failed to check slot booked: %w", err)
	}
	if booked {
		return nil, ErrSlotAlreadyBooked
	}

	var conferenceLink *string
	if createConferenceLink {
		link := generateConferenceLink()
		conferenceLink = &link
	}

	booking := &domain.Booking{
		ID:             uuid.New(),
		SlotID:         slotID,
		UserID:         userID,
		Status:         domain.BookingStatusActive,
		ConferenceLink: conferenceLink,
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.bookingRepo.Create(ctx, booking); err != nil {
		return nil, fmt.Errorf("failed to create booking: %w", err)
	}

	return booking, nil
}

func (s *BookingService) ListAllBookings(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 20 {
		pageSize = 20
	}
	return s.bookingRepo.GetAll(ctx, page, pageSize)
}

func (s *BookingService) ListUserBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	return s.bookingRepo.GetByUserID(ctx, userID)
}

func generateConferenceLink() string {
	// Заглушка в рамках тестового задания
	return "https://meet.example.com/" + uuid.New().String()
}
