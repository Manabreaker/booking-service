package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"booking-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	queryCreateSlot = `
		INSERT INTO slots (id, room_id, start_time, end_time)
		VALUES ($1, $2, $3, $4)
	`
	queryGetSlot = `
		SELECT id, room_id, start_time, end_time
		FROM slots
		WHERE id = $1
	`
	queryGetAvailableSlots = `
		SELECT s.id, s.room_id, s.start_time, s.end_time
		FROM slots s
		LEFT JOIN bookings b ON s.id = b.slot_id AND b.status = 'active'
		WHERE s.room_id = $1
		AND s.start_time >= $2
		AND s.start_time < $3
		AND b.id IS NULL
		ORDER BY s.start_time
	`
)

type SlotRepository struct {
	db *pgxpool.Pool
}

func NewSlotRepository(db *pgxpool.Pool) *SlotRepository {
	// db.Ping()
	// ...
	return &SlotRepository{db: db}
}

func (r *SlotRepository) CreateBatch(ctx context.Context, slots []domain.Slot) error {
	batch := &pgx.Batch{}
	for _, slot := range slots {
		batch.Queue(queryCreateSlot, slot.ID, slot.RoomID, slot.StartTime, slot.EndTime)
	}
	br := r.db.SendBatch(ctx, batch)
	defer func(br pgx.BatchResults) {
		err := br.Close()
		if err != nil {
			fmt.Println(err)
		}
		// Всё-таки лучше отлавливать все ошибки
	}(br)

	for range slots {
		_, err := br.Exec()
		if err != nil {
			return fmt.Errorf("failed to insert slot: %w", err)
		}
	}
	return nil
}

func (r *SlotRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Slot, error) {
	var s domain.Slot
	err := r.db.QueryRow(ctx, queryGetSlot, id).Scan(
		&s.ID, &s.RoomID, &s.StartTime, &s.EndTime,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get slot: %w", err)
	}
	return &s, nil
}

func (r *SlotRepository) GetAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	rows, err := r.db.Query(ctx, queryGetAvailableSlots, roomID, startOfDay, endOfDay)
	if err != nil {
		return nil, fmt.Errorf("failed to query slots: %w", err)
	}
	defer rows.Close()

	var slots []domain.Slot
	for rows.Next() {
		var s domain.Slot
		err := rows.Scan(
			&s.ID,
			&s.RoomID,
			&s.StartTime,
			&s.EndTime,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan slot: %w", err)
		}

		slots = append(slots, s)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}
	return slots, nil
}
