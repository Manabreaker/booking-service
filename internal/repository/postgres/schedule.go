package postgres

import (
	"context"
	"errors"
	"fmt"

	"booking-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	queryCreateSchedule = `
    INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time, created_at)
    VALUES ($1, $2, $3, $4, $5, $6)
`
	queryGetScheduleByRoomID = `
    SELECT id, room_id, days_of_week, start_time, end_time, created_at
    FROM schedules
    WHERE room_id = $1
`
)

type ScheduleRepository struct {
	db *pgxpool.Pool
}

func NewScheduleRepository(db *pgxpool.Pool) *ScheduleRepository {
	// db.Ping()
	// ...
	return &ScheduleRepository{db: db}
}

func (r *ScheduleRepository) Create(ctx context.Context, schedule *domain.Schedule) error {
	_, err := r.db.Exec(ctx, queryCreateSchedule,
		schedule.ID,
		schedule.RoomID,
		schedule.DaysOfWeek,
		schedule.StartTime,
		schedule.EndTime,
		schedule.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create schedule: %w", err)
	}
	return err
}

func (r *ScheduleRepository) GetByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedule, error) {
	var s domain.Schedule
	err := r.db.QueryRow(ctx, queryGetScheduleByRoomID, roomID).Scan(
		&s.ID,
		&s.RoomID,
		&s.DaysOfWeek,
		&s.StartTime,
		&s.EndTime,
		&s.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get schedule: %w", err)
	}

	return &s, nil
}
