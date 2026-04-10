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
	queryFindAllRooms = `SELECT id, name, description, capacity, created_at FROM rooms`
	queryFindRoomByID = `SELECT id, name, description, capacity, created_at FROM rooms WHERE id = $1`
	queryCreateRoom   = ` INSERT INTO rooms (id, name, description, capacity, created_at) VALUES ($1, $2, $3, $4, $5)`
)

type RoomRepository struct {
	db *pgxpool.Pool
}

func NewRoomRepository(db *pgxpool.Pool) *RoomRepository {
	// db.Ping()
	// ...
	return &RoomRepository{db: db}
}

func (r *RoomRepository) Create(ctx context.Context, room domain.Room) error {
	// log.Printf(
	// 	"Inserting room: ID=%s, Name=%s, Description=%v, Capacity=%v",
	// 	room.ID, room.Name, room.Description, room.Capacity,
	// )
	_, err := r.db.Exec(ctx, queryCreateRoom,
		room.ID,
		room.Name,
		room.Description,
		room.Capacity,
		room.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create room: %w", err)
	}
	return err
}

func (r *RoomRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Room, error) {
	var room domain.Room
	err := r.db.QueryRow(ctx, queryFindRoomByID, id).Scan(
		&room.ID,
		&room.Name,
		&room.Description,
		&room.Capacity,
		&room.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get room: %w", err)
	}
	return &room, nil
}

func (r *RoomRepository) GetAll(ctx context.Context) ([]domain.Room, error) {
	rows, err := r.db.Query(ctx, queryFindAllRooms)
	if err != nil {
		return nil, fmt.Errorf("failed to query rooms: %w", err)
	}
	defer rows.Close()

	var rooms []domain.Room
	for rows.Next() {
		var room domain.Room
		err := rows.Scan(
			&room.ID,
			&room.Name,
			&room.Description,
			&room.Capacity,
			&room.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan room: %w", err)
		}

		rooms = append(rooms, room)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return rooms, nil
}
