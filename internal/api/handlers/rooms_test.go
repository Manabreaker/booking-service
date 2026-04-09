package handlers

import (
	"booking-service/internal/api"
	"booking-service/internal/domain"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockRoomService struct {
	mock.Mock
}

func (m *MockRoomService) Create(ctx context.Context, name string, description *string, capacity *int) (*domain.Room, error) {
	args := m.Called(ctx, name, description, capacity)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Room), args.Error(1)
}

func (m *MockRoomService) GetAll(ctx context.Context) ([]domain.Room, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.Room), args.Error(1)
}

func (m *MockRoomService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Room, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Room), args.Error(1)
}

func TestRoomHandler_GetRoomsList(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("успешное получение списка", func(t *testing.T) {
		expectedRooms := []domain.Room{
			{ID: uuid.New(), Name: "Комната 1"},
			{ID: uuid.New(), Name: "Комната 2"},
		}
		mockService := new(MockRoomService)
		mockService.On("GetAll", mock.Anything).Return(expectedRooms, nil)

		handler := NewRoomHandler(mockService)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/rooms/list", nil)
		c.Set("role", api.UserRoleUser)

		handler.GetRoomsList(c)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp struct {
			Rooms []api.Room `json:"rooms"`
		}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Len(t, resp.Rooms, 2)
		assert.Equal(t, expectedRooms[0].Name, resp.Rooms[0].Name)

		mockService.AssertExpectations(t)
	})

	t.Run("ошибка сервиса", func(t *testing.T) {
		mockService := new(MockRoomService)
		mockService.On("GetAll", mock.Anything).Return([]domain.Room(nil), errors.New("db error"))

		handler := NewRoomHandler(mockService)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/rooms/list", nil)
		c.Set("role", api.UserRoleUser)

		handler.GetRoomsList(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.INTERNALERROR, resp.Error.Code)
		assert.Contains(t, resp.Error.Message, "failed to fetch rooms")
	})
}

func TestRoomHandler_PostRoomsCreate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	name := "Тестовая комната"
	description := "Небольшая"
	capacity := 5

	t.Run("успешное создание", func(t *testing.T) {
		createdRoom := &domain.Room{
			ID:          uuid.New(),
			Name:        name,
			Description: &description,
			Capacity:    &capacity,
		}
		mockService := new(MockRoomService)
		mockService.On("Create", mock.Anything, name, &description, &capacity).Return(createdRoom, nil)

		handler := NewRoomHandler(mockService)

		body := map[string]any{
			"name":        name,
			"description": description,
			"capacity":    capacity,
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/rooms/create", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("role", api.UserRoleAdmin)

		handler.PostRoomsCreate(c)

		assert.Equal(t, http.StatusCreated, w.Code)
		var resp struct {
			Room api.Room `json:"room"`
		}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, name, resp.Room.Name)
		assert.Equal(t, description, *resp.Room.Description)
		assert.Equal(t, capacity, *resp.Room.Capacity)

		mockService.AssertExpectations(t)
	})

	t.Run("ошибка сервиса", func(t *testing.T) {
		mockService := new(MockRoomService)
		mockService.On("Create", mock.Anything, name, &description, &capacity).Return(nil, errors.New("creation failed"))

		handler := NewRoomHandler(mockService)

		body := map[string]any{
			"name":        name,
			"description": description,
			"capacity":    capacity,
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/rooms/create", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("role", api.UserRoleAdmin)

		handler.PostRoomsCreate(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.INTERNALERROR, resp.Error.Code)
		assert.Contains(t, resp.Error.Message, "failed to create room")

		mockService.AssertExpectations(t)
	})

	t.Run("недостаточно прав (не admin)", func(t *testing.T) {
		handler := NewRoomHandler(nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/rooms/create", bytes.NewReader([]byte("{}")))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("role", api.UserRoleUser) // не admin

		handler.PostRoomsCreate(c)

		assert.Equal(t, http.StatusForbidden, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.FORBIDDEN, resp.Error.Code)
	})
}
