package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "booking-service/docs"
	"booking-service/internal/api"
	"booking-service/internal/api/handlers"
	"booking-service/internal/api/middleware"
	"booking-service/internal/config"
	"booking-service/internal/repository/postgres"
	"booking-service/internal/server"
	"booking-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("failed to load config:", err)
	}

	rootCtx, rootCancel := context.WithCancel(context.Background())
	defer rootCancel()
	pool, err := pgxpool.New(rootCtx, cfg.DBURL) // Ты же передаешь контекст, стало быть знаешь что он нужен? Почему бы не использовать...
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}
	defer pool.Close()

	// main не для того чтобы вот так стопкой переменный объявлять
	bookingRepo := postgres.NewBookingRepository(pool)   // Переменная используется один, может лучше внутри той функции её получить?
	roomRepo := postgres.NewRoomRepository(pool)         // Переменная используется один, может лучше внутри той функции её получить?
	scheduleRepo := postgres.NewScheduleRepository(pool) // Переменная используется один, может лучше внутри той функции её получить?
	slotRepo := postgres.NewSlotRepository(pool)

	// Я не фанат комментариев, но в этом случае лучше написать:
	//
	// Services
	bookingService := service.NewBookingService(slotRepo, bookingRepo)
	roomService := service.NewRoomService(roomRepo)
	slotService := service.NewSlotService(roomService, slotRepo)
	scheduleService := service.NewScheduleService(roomService, scheduleRepo, slotRepo)

	// Handlers
	bookingHandler := handlers.NewBookingHandler(bookingService)
	roomHandler := handlers.NewRoomHandler(roomService)
	slotHandler := handlers.NewSlotHandler(slotService)
	scheduleHandler := handlers.NewScheduleHandler(scheduleService, cfg.ScheduleDurationDays)
	dummyLoginHandler := handlers.NewPostDummyLogin(cfg)

	bookingServer := server.NewServer( // не повторяй имя пакета
		bookingHandler,
		roomHandler,
		scheduleHandler,
		slotHandler,
		dummyLoginHandler,
	)

	// Ни разу не видел ни gin, ни chi, ни gorillaMux в больших проектах
	// я тоже прыгал с одного фреймворка на другой, но лучший это "net/http"
	r := gin.Default()
	r.GET("/_info", handlers.GetInfo)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	auth := r.Group("/")
	// У тебя все запросы требуют чтобы пользователь был авторизован?
	// а как авторизоваться тогда?
	auth.Use(middleware.AuthMiddleware([]byte(cfg.JWTSecret)))
	api.RegisterHandlers(auth, bookingServer)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down bookingServer...")

	ctxShutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer func() {
		cancel()
		if err := srv.Shutdown(ctxShutdown); err != nil {
			log.Fatal("Server forced to shutdown:", err)
		}
		log.Println("Server exiting")
	}()
	// Так мы гарантированно отключимся
}
