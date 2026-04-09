package handlers

import (
	"booking-service/internal/api"
	"booking-service/internal/domain"
	"booking-service/internal/service"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockSlotService struct {
	mock.Mock
}

func (m *MockSlotService) GetAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
	args := m.Called(ctx, roomID, date)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Slot), args.Error(1)
}
func TestSlotHandler_GetRoomsRoomIdSlotsList(t *testing.T) {
	gin.SetMode(gin.TestMode)

	roomID := uuid.New()
	dateStr := "2026-03-25"
	date, _ := time.Parse("2006-01-02", dateStr)

	expectedSlots := []domain.Slot{
		{ID: uuid.New(), RoomID: roomID, StartTime: date.Add(9 * time.Hour), EndTime: date.Add(9*time.Hour + 30*time.Minute)},
		{ID: uuid.New(), RoomID: roomID, StartTime: date.Add(10 * time.Hour), EndTime: date.Add(10*time.Hour + 30*time.Minute)},
	}

	t.Run("успешное получение слотов", func(t *testing.T) {
		mockService := new(MockSlotService)
		mockService.On("GetAvailable", mock.Anything, roomID, date).Return(expectedSlots, nil)

		handler := NewSlotHandler(mockService)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "roomId", Value: roomID.String()}}
		c.Request = httptest.NewRequest("GET", "/rooms/"+roomID.String()+"/slots/list?date="+dateStr, nil)

		params := api.GetRoomsRoomIdSlotsListParams{Date: api.Date{Time: date}}
		handler.GetRoomsRoomIdSlotsList(c, roomID, params)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp struct {
			Slots []api.Slot `json:"slots"`
		}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Len(t, resp.Slots, 2)
		assert.Equal(t, expectedSlots[0].ID, resp.Slots[0].Id)
		assert.Equal(t, expectedSlots[1].StartTime, resp.Slots[1].Start)

		mockService.AssertExpectations(t)
	})

	t.Run("комната не найдена", func(t *testing.T) {
		mockService := new(MockSlotService)
		mockService.On("GetAvailable", mock.Anything, roomID, date).Return(nil, service.ErrRoomNotFound)

		handler := NewSlotHandler(mockService)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "roomId", Value: roomID.String()}}
		c.Request = httptest.NewRequest("GET", "/rooms/"+roomID.String()+"/slots/list?date="+dateStr, nil)
		c.Set("role", api.UserRoleUser)

		params := api.GetRoomsRoomIdSlotsListParams{Date: api.Date{Time: date}}
		handler.GetRoomsRoomIdSlotsList(c, roomID, params)

		assert.Equal(t, http.StatusNotFound, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.ROOMNOTFOUND, resp.Error.Code)

		mockService.AssertExpectations(t)
	})

	t.Run("внутренняя ошибка сервиса", func(t *testing.T) {
		mockService := new(MockSlotService)
		mockService.On("GetAvailable", mock.Anything, roomID, date).Return(nil, errors.New("unexpected error"))

		handler := NewSlotHandler(mockService)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "roomId", Value: roomID.String()}}
		c.Request = httptest.NewRequest("GET", "/rooms/"+roomID.String()+"/slots/list?date="+dateStr, nil)
		c.Set("role", api.UserRoleUser)

		params := api.GetRoomsRoomIdSlotsListParams{Date: api.Date{Time: date}}
		handler.GetRoomsRoomIdSlotsList(c, roomID, params)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.INTERNALERROR, resp.Error.Code)

		mockService.AssertExpectations(t)
	})
}
