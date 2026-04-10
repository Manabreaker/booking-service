package postgres

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"booking-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	queryCreateBooking = `
		INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	queryGetBooking = `
        SELECT id, slot_id, user_id, status, conference_link, created_at
        FROM bookings
        WHERE id = $1
    `
	queryGetAllBookings = `
	    SELECT id, slot_id, user_id, status, conference_link, created_at
	    FROM bookings
	    ORDER BY created_at DESC
	    LIMIT $1 OFFSET $2
	`
	queryCountAllBookings = `
		SELECT COUNT(*) FROM bookings
	`
	queryGetBookingByUserID = `
	    SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
	    FROM bookings b
	    JOIN slots s ON b.slot_id = s.id
	    WHERE b.user_id = $1 AND s.start_time >= $2 AND b.status = 'active'
	    ORDER BY s.start_time
	`
	queryUpdateBookingStatus = `
        UPDATE bookings SET status = $2 WHERE id = $1
    `
	queryIsSlotBooked = `
        SELECT EXISTS(SELECT 1 FROM bookings WHERE slot_id = $1 AND status = 'active')
    `
)

type BookingRepository struct {
	db *pgxpool.Pool
}

func NewBookingRepository(db *pgxpool.Pool) *BookingRepository {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.Ping(ctx); err != nil {
		log.Fatalf("failed to create db connection: %v", err)
	}
	// А ещё лучше вернуть ошибку, и так в каждом билдере, а то ищи потом
	// Не критично но лучше проверить, иначе зачем вообще билдер ¯\_(ツ)_/¯
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(ctx context.Context, booking *domain.Booking) error {
	_, err := r.db.Exec(ctx, queryCreateBooking,
		booking.ID,
		booking.SlotID,
		booking.UserID,
		booking.Status,
		booking.ConferenceLink,
		booking.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create booking: %w", err)
	}
	return nil
}

func (r *BookingRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	var booking domain.Booking
	err := r.db.QueryRow(ctx, queryGetBooking, id).Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&booking.Status,
		&booking.ConferenceLink,
		&booking.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}
	return &booking, nil
}

func (r *BookingRepository) GetAll(ctx context.Context, pageNumber, pageSize int) ([]domain.Booking, int, error) {
	offset := (pageNumber - 1) * pageSize
	rows, err := r.db.Query(ctx, queryGetAllBookings, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query bookings: %w", err)
	}
	defer rows.Close()

	var bookings []domain.Booking
	for rows.Next() {
		var booking domain.Booking
		err := rows.Scan(
			&booking.ID,
			&booking.SlotID,
			&booking.UserID,
			&booking.Status,
			&booking.ConferenceLink,
			&booking.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan booking: %w", err)
		}
		bookings = append(bookings, booking)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows iteration error: %w", err)
	}

	var total int
	err = r.db.QueryRow(ctx, queryCountAllBookings).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count bookings: %w", err)
	}

	return bookings, total, nil
}

func (r *BookingRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	now := time.Now().UTC()
	rows, err := r.db.Query(ctx, queryGetBookingByUserID, userID, now)
	if err != nil {
		return nil, fmt.Errorf("failed to query user bookings: %w", err)
	}
	defer rows.Close()

	var bookings []domain.Booking
	for rows.Next() {
		var booking domain.Booking
		err := rows.Scan(
			&booking.ID,
			&booking.SlotID,
			&booking.UserID,
			&booking.Status,
			&booking.ConferenceLink,
			&booking.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan booking: %w", err)
		}
		bookings = append(bookings, booking)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}
	return bookings, nil
}

func (r *BookingRepository) IsSlotBooked(ctx context.Context, slotID uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, queryIsSlotBooked, slotID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check slot booked: %w", err)
	}
	return exists, nil
}

func (r *BookingRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BookingStatus) error {
	_, err := r.db.Exec(ctx, queryUpdateBookingStatus, id, status)
	if err != nil {
		return fmt.Errorf("failed to update booking status: %w", err)
	}
	return nil
}
