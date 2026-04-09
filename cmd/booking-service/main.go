package main

import (
	_ "booking-service/docs"
	"booking-service/internal/api"
	"booking-service/internal/api/handlers"
	"booking-service/internal/api/middleware"
	"booking-service/internal/config"
	"booking-service/internal/repository/postgres"
	"booking-service/internal/server"
	"booking-service/internal/service"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	pool, err := pgxpool.New(context.Background(), cfg.DBURL)
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}
	defer pool.Close()

	bookingRepo := postgres.NewBookingRepository(pool)
	roomRepo := postgres.NewRoomRepository(pool)
	scheduleRepo := postgres.NewScheduleRepository(pool)
	slotRepo := postgres.NewSlotRepository(pool)

	bookingService := service.NewBookingService(slotRepo, bookingRepo)
	roomService := service.NewRoomService(roomRepo)
	slotService := service.NewSlotService(roomService, slotRepo)
	scheduleService := service.NewScheduleService(roomService, scheduleRepo, slotRepo)

	bookingHandler := handlers.NewBookingHandler(bookingService)
	roomHandler := handlers.NewRoomHandler(roomService)
	slotHandler := handlers.NewSlotHandler(slotService)
	scheduleHandler := handlers.NewScheduleHandler(scheduleService, cfg.ScheduleDurationDays)
	dummyLoginHandler := handlers.NewPostDummyLogin(cfg)

	server := server.NewServer(
		bookingHandler,
		roomHandler,
		scheduleHandler,
		slotHandler,
		dummyLoginHandler,
	)

	r := gin.Default()
	r.GET("/_info", handlers.GetInfo)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware([]byte(cfg.JWTSecret)))
	api.RegisterHandlers(auth, server)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctxShutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctxShutdown); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}
	log.Println("Server exiting")
}
