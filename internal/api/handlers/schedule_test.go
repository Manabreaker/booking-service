package handlers

import (
	"booking-service/internal/api"
	"booking-service/internal/domain"
	"booking-service/internal/service"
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

const scheduleDaysAhead = 14

type MockScheduleService struct {
	mock.Mock
}

func (m *MockScheduleService) CreateSchedule(ctx context.Context, roomID uuid.UUID, daysOfWeek []int, startTime, endTime string, daysAhead int) (*domain.Schedule, error) {
	args := m.Called(ctx, roomID, daysOfWeek, startTime, endTime, daysAhead)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Schedule), args.Error(1)
}

func TestScheduleHandler_PostRoomsRoomIdScheduleCreate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	roomID := uuid.New()
	daysOfWeek := []int{1, 2, 3, 4, 5}
	startTime := "09:00"
	endTime := "18:00"

	expectedSchedule := &domain.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
	}

	t.Run("успешное создание", func(t *testing.T) {
		mockService := new(MockScheduleService)
		mockService.On("CreateSchedule", mock.Anything, roomID, daysOfWeek, startTime, endTime, scheduleDaysAhead).Return(expectedSchedule, nil)

		handler := NewScheduleHandler(mockService, scheduleDaysAhead)

		body := map[string]any{
			"daysOfWeek": daysOfWeek,
			"startTime":  startTime,
			"endTime":    endTime,
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "roomId", Value: roomID.String()}}
		c.Request = httptest.NewRequest("POST", "/rooms/"+roomID.String()+"/schedule/create", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("role", api.UserRoleAdmin)

		handler.PostRoomsRoomIdScheduleCreate(c, roomID)

		assert.Equal(t, http.StatusCreated, w.Code)
		var resp struct {
			Schedule api.Schedule `json:"schedule"`
		}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, expectedSchedule.ID, *resp.Schedule.Id)
		assert.Equal(t, expectedSchedule.RoomID, resp.Schedule.RoomId)
		assert.Equal(t, expectedSchedule.DaysOfWeek, resp.Schedule.DaysOfWeek)
		assert.Equal(t, expectedSchedule.StartTime, resp.Schedule.StartTime)
		assert.Equal(t, expectedSchedule.EndTime, resp.Schedule.EndTime)

		mockService.AssertExpectations(t)
	})

	t.Run("неверный формат roomId", func(t *testing.T) {
		handler := NewScheduleHandler(nil, scheduleDaysAhead)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "roomId", Value: "not-a-uuid"}}
		c.Request = httptest.NewRequest("POST", "/rooms/not-a-uuid/schedule/create", nil)
		c.Set("role", api.UserRoleAdmin)

		handler.PostRoomsRoomIdScheduleCreate(c, uuid.Nil)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.INVALIDREQUEST, resp.Error.Code)
	})

	t.Run("неверный JSON", func(t *testing.T) {
		handler := NewScheduleHandler(nil, scheduleDaysAhead)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "roomId", Value: roomID.String()}}
		c.Request = httptest.NewRequest("POST", "/rooms/"+roomID.String()+"/schedule/create", bytes.NewReader([]byte("invalid")))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("role", api.UserRoleAdmin)

		handler.PostRoomsRoomIdScheduleCreate(c, roomID)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.INVALIDREQUEST, resp.Error.Code)
	})

	t.Run("некорректные дни недели (вне диапазона 1-7)", func(t *testing.T) {
		mockService := new(MockScheduleService)
		invalidDays := []int{0, 8}

		mockService.On("CreateSchedule", mock.Anything, roomID, invalidDays, startTime, endTime, scheduleDaysAhead).
			Return(nil, service.ErrInvalidDaysOfWeek)

		handler := NewScheduleHandler(mockService, scheduleDaysAhead)

		body := map[string]any{
			"daysOfWeek": invalidDays,
			"startTime":  startTime,
			"endTime":    endTime,
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "roomId", Value: roomID.String()}}
		c.Request = httptest.NewRequest("POST", "/rooms/"+roomID.String()+"/schedule/create", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("role", api.UserRoleAdmin)

		handler.PostRoomsRoomIdScheduleCreate(c, roomID)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.INVALIDREQUEST, resp.Error.Code)
		assert.Contains(t, resp.Error.Message, "daysOfWeek must be between 1 and 7")

		mockService.AssertExpectations(t)
	})

	t.Run("комната не найдена", func(t *testing.T) {
		mockService := new(MockScheduleService)
		mockService.On("CreateSchedule", mock.Anything, roomID, daysOfWeek, startTime, endTime, scheduleDaysAhead).Return(nil, service.ErrRoomNotFound)

		handler := NewScheduleHandler(mockService, scheduleDaysAhead)

		body := map[string]any{
			"daysOfWeek": daysOfWeek,
			"startTime":  startTime,
			"endTime":    endTime,
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "roomId", Value: roomID.String()}}
		c.Request = httptest.NewRequest("POST", "/rooms/"+roomID.String()+"/schedule/create", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("role", api.UserRoleAdmin)

		handler.PostRoomsRoomIdScheduleCreate(c, roomID)

		assert.Equal(t, http.StatusNotFound, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.ROOMNOTFOUND, resp.Error.Code)

		mockService.AssertExpectations(t)
	})

	t.Run("расписание уже существует", func(t *testing.T) {
		mockService := new(MockScheduleService)
		mockService.On("CreateSchedule", mock.Anything, roomID, daysOfWeek, startTime, endTime, scheduleDaysAhead).Return(nil, service.ErrScheduleAlreadyExists)

		handler := NewScheduleHandler(mockService, scheduleDaysAhead)

		body := map[string]any{
			"daysOfWeek": daysOfWeek,
			"startTime":  startTime,
			"endTime":    endTime,
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "roomId", Value: roomID.String()}}
		c.Request = httptest.NewRequest("POST", "/rooms/"+roomID.String()+"/schedule/create", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("role", api.UserRoleAdmin)

		handler.PostRoomsRoomIdScheduleCreate(c, roomID)

		assert.Equal(t, http.StatusConflict, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.SCHEDULEEXISTS, resp.Error.Code)

		mockService.AssertExpectations(t)
	})

	t.Run("внутренняя ошибка сервиса", func(t *testing.T) {
		mockService := new(MockScheduleService)
		mockService.On("CreateSchedule", mock.Anything, roomID, daysOfWeek, startTime, endTime, scheduleDaysAhead).Return(nil, errors.New("unexpected error"))

		handler := NewScheduleHandler(mockService, scheduleDaysAhead)

		body := map[string]any{
			"daysOfWeek": daysOfWeek,
			"startTime":  startTime,
			"endTime":    endTime,
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "roomId", Value: roomID.String()}}
		c.Request = httptest.NewRequest("POST", "/rooms/"+roomID.String()+"/schedule/create", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("role", api.UserRoleAdmin)

		handler.PostRoomsRoomIdScheduleCreate(c, roomID)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.INTERNALERROR, resp.Error.Code)

		mockService.AssertExpectations(t)
	})

	t.Run("недостаточно прав (не admin)", func(t *testing.T) {
		handler := NewScheduleHandler(nil, scheduleDaysAhead)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "roomId", Value: roomID.String()}}
		c.Request = httptest.NewRequest("POST", "/rooms/"+roomID.String()+"/schedule/create", bytes.NewReader([]byte("{}")))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("role", api.UserRoleUser) // недостаточно прав

		handler.PostRoomsRoomIdScheduleCreate(c, roomID)

		assert.Equal(t, http.StatusForbidden, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.FORBIDDEN, resp.Error.Code)
	})
}
