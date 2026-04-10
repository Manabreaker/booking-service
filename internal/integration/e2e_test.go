//go:build integration

// лучше так
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"booking-service/internal/api"
	"booking-service/internal/api/handlers"
	"booking-service/internal/api/middleware"
	"booking-service/internal/config"
	"booking-service/internal/repository/postgres"
	"booking-service/internal/server"
	"booking-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	testpg "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func applyMigrations(t *testing.T, pool *pgxpool.Pool, migrationsDir string) {
	entries, err := os.ReadDir(migrationsDir)
	require.NoError(t, err)

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		data, err := os.ReadFile(filepath.Join(migrationsDir, entry.Name()))
		require.NoError(t, err)

		_, err = pool.Exec(context.Background(), string(data))
		require.NoError(t, err, "failed to apply migration %s", entry.Name())
	}
}

func setupTestDB(t *testing.T) (string, func()) {
	ctx := context.Background()

	postgresContainer, err := testpg.Run(ctx,
		"postgres:15",
		testpg.WithDatabase("testdb"),
		testpg.WithUsername("test"),
		testpg.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second)),
	)
	require.NoError(t, err)

	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)
	defer pool.Close()

	applyMigrations(t, pool, "../../migrations")

	cleanup := func() {
		postgresContainer.Terminate(ctx)
	}
	return connStr, cleanup
}

func setupTestServer(t *testing.T, dbURL string) *gin.Engine {
	gin.SetMode(gin.TestMode)

	pool, err := pgxpool.New(context.Background(), dbURL)
	require.NoError(t, err)

	roomRepo := postgres.NewRoomRepository(pool)
	scheduleRepo := postgres.NewScheduleRepository(pool)
	slotRepo := postgres.NewSlotRepository(pool)
	bookingRepo := postgres.NewBookingRepository(pool)

	roomService := service.NewRoomService(roomRepo)
	slotService := service.NewSlotService(roomService, slotRepo)
	scheduleService := service.NewScheduleService(roomService, scheduleRepo, slotRepo)
	bookingService := service.NewBookingService(slotRepo, bookingRepo)

	roomHandler := handlers.NewRoomHandler(roomService)
	scheduleHandler := handlers.NewScheduleHandler(scheduleService, 14) // 14 дней вперёд
	slotHandler := handlers.NewSlotHandler(slotService)
	bookingHandler := handlers.NewBookingHandler(bookingService)

	cfg := &config.Config{
		JWTSecret:   "test-secret",
		AdminMockID: "11111111-1111-1111-1111-111111111111",
		UserMockID:  "22222222-2222-2222-2222-222222222222",
	}
	dummyLoginHandler := handlers.NewPostDummyLogin(cfg)

	srv := server.NewServer(
		bookingHandler,
		roomHandler,
		scheduleHandler,
		slotHandler,
		dummyLoginHandler,
	)

	r := gin.Default()
	r.GET("/_info", handlers.GetInfo)

	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware([]byte(cfg.JWTSecret)))
	api.RegisterHandlers(auth, srv)

	return r
}

func TestE2E_BookingFlow(t *testing.T) {
	dbURL, cleanup := setupTestDB(t)
	defer cleanup()

	router := setupTestServer(t, dbURL)

	adminToken := getToken(t, router, api.UserRoleAdmin)
	userToken := getToken(t, router, api.UserRoleUser)

	// 1. Создаём комнату
	roomID := createRoom(t, router, adminToken, "Переговорка в Авито", 2)

	// 2. Создаём расписание
	createSchedule(t, router, adminToken, roomID)

	// 3. Получаем слоты на сегодня
	slots := getSlots(t, router, adminToken, roomID)
	require.NotEmpty(t, slots, "no slots generated")

	// 4. Создаём бронь на первый слот
	bookingID := createBooking(t, router, userToken, slots[0].Id)

	// 5. Отменяем бронь
	cancelBooking(t, router, userToken, bookingID)

	t.Log("E2E тест успешно пройден: room -> schedule -> booking -> cancel")
}

func getToken(t *testing.T, router *gin.Engine, role api.UserRole) string {
	reqBody := map[string]api.UserRole{"role": role}
	jsonBody, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/dummyLogin", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var resp api.Token
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	return resp.Token
}

func createRoom(t *testing.T, router *gin.Engine, token, name string, capacity int) string {
	body := map[string]any{"name": name, "capacity": capacity}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/rooms/create", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	var resp struct {
		Room api.Room `json:"room"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	return resp.Room.Id.String()
}

func createSchedule(t *testing.T, router *gin.Engine, token, roomID string) {
	body := map[string]any{
		"daysOfWeek": []int{1, 2, 3, 4, 5},
		"startTime":  "09:00",
		"endTime":    "18:00",
	}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/rooms/"+roomID+"/schedule/create", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)
}

func getSlots(t *testing.T, router *gin.Engine, token, roomID string) []api.Slot {
	date := time.Now().UTC().Format("2006-01-02")
	req := httptest.NewRequest("GET", "/rooms/"+roomID+"/slots/list?date="+date, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var resp struct {
		Slots []api.Slot `json:"slots"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	return resp.Slots
}

func createBooking(t *testing.T, router *gin.Engine, token string, slotID uuid.UUID) uuid.UUID {
	body := map[string]any{"slotId": slotID}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/bookings/create", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	var resp struct {
		Booking api.Booking `json:"booking"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	return resp.Booking.Id
}

func cancelBooking(t *testing.T, router *gin.Engine, token string, bookingID uuid.UUID) {
	req := httptest.NewRequest("POST", "/bookings/"+bookingID.String()+"/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
