package main

import (
	"booking-service/internal/config"
	"booking-service/internal/domain"
	"booking-service/internal/repository/postgres"
	"booking-service/internal/service"
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("failed to load config:", err)
	}

	pool, err := pgxpool.New(ctx, cfg.DBURL)
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}
	defer pool.Close()

	roomRepo := postgres.NewRoomRepository(pool)
	scheduleRepo := postgres.NewScheduleRepository(pool)
	slotRepo := postgres.NewSlotRepository(pool)

	roomService := service.NewRoomService(roomRepo)
	scheduleService := service.NewScheduleService(roomService, scheduleRepo, slotRepo)

	roomID := uuid.New()
	now := time.Now().UTC()
	description := "Для выполнения тестового задания"
	capacity := 1
	room := &domain.Room{
		ID:          roomID,
		Name:        "Переговорная в Авито",
		Description: &description,
		Capacity:    &capacity,
		CreatedAt:   &now,
	}
	if err := roomRepo.Create(ctx, *room); err != nil {
		log.Fatal("failed to create room:", err)
	}
	log.Printf("✅ Создана комната: ID=%s, Name=%s", roomID, room.Name)

	daysOfWeek := []int{1, 2, 3, 4, 5}
	startTime := "09:00"
	endTime := "18:00"
	daysAhead := 14

	schedule, err := scheduleService.CreateSchedule(ctx, roomID, daysOfWeek, startTime, endTime, daysAhead)
	if err != nil {
		log.Fatal("failed to create schedule and generate slots:", err)
	}
	log.Printf("✅ Создано расписание: ID=%s, Days=%v, Time=%s–%s", schedule.ID, schedule.DaysOfWeek, schedule.StartTime, schedule.EndTime)
	log.Printf("✅ Сгенерировано %d слотов на ближайшие %d дней", daysAhead*len(daysOfWeek)*2, daysAhead) // примерное кол-во

	log.Println("🎉 Наполнение БД тестовыми данными успешно завершено!")
}
