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

type MockBookingService struct {
	mock.Mock
}

func (m *MockBookingService) CreateBooking(ctx context.Context, userID, slotID uuid.UUID, createConferenceLink bool) (*domain.Booking, error) {
	args := m.Called(ctx, userID, slotID, createConferenceLink)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Booking), args.Error(1)
}

func (m *MockBookingService) CancelBooking(ctx context.Context, userID, bookingID uuid.UUID) (*domain.Booking, error) {
	args := m.Called(ctx, userID, bookingID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Booking), args.Error(1)
}

func (m *MockBookingService) ListUserBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]domain.Booking), args.Error(1)
}

func (m *MockBookingService) ListAllBookings(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error) {
	args := m.Called(ctx, page, pageSize)
	return args.Get(0).([]domain.Booking), args.Int(1), args.Error(2)
}

func TestBookingHandler_PostBookingsCreate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := uuid.New()
	slotID := uuid.New()

	t.Run("успешное создание брони", func(t *testing.T) {
		expectedBooking := &domain.Booking{
			ID:     uuid.New(),
			SlotID: slotID,
			UserID: userID,
			Status: domain.BookingStatusActive,
		}
		mockService := new(MockBookingService)
		mockService.On("CreateBooking", mock.Anything, userID, slotID, false).Return(expectedBooking, nil)

		handler := NewBookingHandler(mockService)

		body := map[string]any{"slotId": slotID}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/bookings/create", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("userID", userID)
		c.Set("role", api.UserRoleUser)

		handler.PostBookingsCreate(c)

		assert.Equal(t, http.StatusCreated, w.Code)
		var resp struct {
			Booking api.Booking `json:"booking"`
		}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, expectedBooking.ID, resp.Booking.Id)
		assert.Equal(t, expectedBooking.SlotID, resp.Booking.SlotId)
		assert.Equal(t, expectedBooking.UserID, resp.Booking.UserId)
		assert.Equal(t, api.Active, resp.Booking.Status)

		mockService.AssertExpectations(t)
	})

	t.Run("создание со ссылкой на конференцию", func(t *testing.T) {
		conferenceLink := "https://meet.example.com/123"
		expectedBooking := &domain.Booking{
			ID:             uuid.New(),
			SlotID:         slotID,
			UserID:         userID,
			Status:         domain.BookingStatusActive,
			ConferenceLink: &conferenceLink,
		}
		mockService := new(MockBookingService)
		mockService.On("CreateBooking", mock.Anything, userID, slotID, true).Return(expectedBooking, nil)

		handler := NewBookingHandler(mockService)

		body := map[string]any{"slotId": slotID, "createConferenceLink": true}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/bookings/create", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("userID", userID)
		c.Set("role", api.UserRoleUser)

		handler.PostBookingsCreate(c)

		assert.Equal(t, http.StatusCreated, w.Code)
		var resp struct {
			Booking api.Booking `json:"booking"`
		}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.NotNil(t, resp.Booking.ConferenceLink)
		assert.Equal(t, *expectedBooking.ConferenceLink, *resp.Booking.ConferenceLink)

		mockService.AssertExpectations(t)
	})

	t.Run("ошибка сервиса", func(t *testing.T) {
		mockService := new(MockBookingService)
		mockService.On("CreateBooking", mock.Anything, userID, slotID, false).Return(nil, errors.New("db error"))

		handler := NewBookingHandler(mockService)

		body := map[string]any{"slotId": slotID}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/bookings/create", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("userID", userID)
		c.Set("role", api.UserRoleUser)

		handler.PostBookingsCreate(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.INTERNALERROR, resp.Error.Code)

		mockService.AssertExpectations(t)
	})

	t.Run("недостаточно прав (не user)", func(t *testing.T) {
		handler := NewBookingHandler(nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/bookings/create", bytes.NewReader([]byte("{}")))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("userID", userID)
		c.Set("role", api.UserRoleAdmin)

		handler.PostBookingsCreate(c)

		assert.Equal(t, http.StatusForbidden, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.FORBIDDEN, resp.Error.Code)
	})

	t.Run("слот не найден", func(t *testing.T) {
		mockService := new(MockBookingService)
		mockService.On("CreateBooking", mock.Anything, userID, slotID, false).Return(nil, service.ErrSlotNotFound)

		handler := NewBookingHandler(mockService)

		body := map[string]any{"slotId": slotID}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/bookings/create", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("userID", userID)
		c.Set("role", api.UserRoleUser)

		handler.PostBookingsCreate(c)

		assert.Equal(t, http.StatusNotFound, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.SLOTNOTFOUND, resp.Error.Code)

		mockService.AssertExpectations(t)
	})

	t.Run("слот уже забронирован", func(t *testing.T) {
		mockService := new(MockBookingService)
		mockService.On("CreateBooking", mock.Anything, userID, slotID, false).Return(nil, service.ErrSlotAlreadyBooked)

		handler := NewBookingHandler(mockService)

		body := map[string]any{"slotId": slotID}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/bookings/create", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("userID", userID)
		c.Set("role", api.UserRoleUser)

		handler.PostBookingsCreate(c)

		assert.Equal(t, http.StatusConflict, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.SLOTALREADYBOOKED, resp.Error.Code)

		mockService.AssertExpectations(t)
	})

	t.Run("слот в прошлом", func(t *testing.T) {
		mockService := new(MockBookingService)
		mockService.On("CreateBooking", mock.Anything, userID, slotID, false).Return(nil, service.ErrSlotInPast)

		handler := NewBookingHandler(mockService)

		body := map[string]any{"slotId": slotID}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/bookings/create", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("userID", userID)
		c.Set("role", api.UserRoleUser)

		handler.PostBookingsCreate(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.INVALIDREQUEST, resp.Error.Code)

		mockService.AssertExpectations(t)
	})
}

func TestBookingHandler_PostBookingsBookingIdCancel(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := uuid.New()
	bookingID := uuid.New()
	expectedBooking := &domain.Booking{
		ID:     bookingID,
		UserID: userID,
		Status: domain.BookingStatusCancelled,
	}

	t.Run("успешная отмена", func(t *testing.T) {
		mockService := new(MockBookingService)
		mockService.On("CancelBooking", mock.Anything, userID, bookingID).Return(expectedBooking, nil)

		handler := NewBookingHandler(mockService)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "bookingId", Value: bookingID.String()}}
		c.Request = httptest.NewRequest("POST", "/bookings/"+bookingID.String()+"/cancel", nil)
		c.Set("userID", userID)
		c.Set("role", api.UserRoleUser)

		handler.PostBookingsBookingIdCancel(c, bookingID)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp struct {
			Booking api.Booking `json:"booking"`
		}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, expectedBooking.ID, resp.Booking.Id)
		assert.Equal(t, api.Cancelled, resp.Booking.Status)

		mockService.AssertExpectations(t)
	})

	t.Run("бронь не найдена", func(t *testing.T) {
		mockService := new(MockBookingService)
		mockService.On("CancelBooking", mock.Anything, userID, bookingID).Return(nil, service.ErrBookingNotFound)

		handler := NewBookingHandler(mockService)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "bookingId", Value: bookingID.String()}}
		c.Request = httptest.NewRequest("POST", "/bookings/"+bookingID.String()+"/cancel", nil)
		c.Set("userID", userID)
		c.Set("role", api.UserRoleUser)

		handler.PostBookingsBookingIdCancel(c, bookingID)

		assert.Equal(t, http.StatusNotFound, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.BOOKINGNOTFOUND, resp.Error.Code)
	})

	t.Run("чужая бронь", func(t *testing.T) {
		mockService := new(MockBookingService)
		mockService.On("CancelBooking", mock.Anything, userID, bookingID).Return(nil, service.ErrForbidden)

		handler := NewBookingHandler(mockService)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "bookingId", Value: bookingID.String()}}
		c.Request = httptest.NewRequest("POST", "/bookings/"+bookingID.String()+"/cancel", nil)
		c.Set("userID", userID)
		c.Set("role", api.UserRoleUser)

		handler.PostBookingsBookingIdCancel(c, bookingID)

		assert.Equal(t, http.StatusForbidden, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.FORBIDDEN, resp.Error.Code)
	})

	t.Run("недостаточно прав (не user)", func(t *testing.T) {
		handler := NewBookingHandler(nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "bookingId", Value: bookingID.String()}}
		c.Request = httptest.NewRequest("POST", "/bookings/"+bookingID.String()+"/cancel", nil)
		c.Set("userID", userID)
		c.Set("role", api.UserRoleAdmin)

		handler.PostBookingsBookingIdCancel(c, bookingID)

		assert.Equal(t, http.StatusForbidden, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.FORBIDDEN, resp.Error.Code)
	})
}

func TestBookingHandler_GetBookingsMy(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := uuid.New()
	expectedBookings := []domain.Booking{
		{ID: uuid.New(), UserID: userID, Status: domain.BookingStatusActive},
		{ID: uuid.New(), UserID: userID, Status: domain.BookingStatusActive},
	}

	t.Run("успешное получение", func(t *testing.T) {
		mockService := new(MockBookingService)
		mockService.On("ListUserBookings", mock.Anything, userID).Return(expectedBookings, nil)

		handler := NewBookingHandler(mockService)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/bookings/my", nil)
		c.Set("userID", userID)
		c.Set("role", api.UserRoleUser)

		handler.GetBookingsMy(c)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp struct {
			Bookings []api.Booking `json:"bookings"`
		}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Len(t, resp.Bookings, 2)

		mockService.AssertExpectations(t)
	})

	t.Run("ошибка сервиса", func(t *testing.T) {
		mockService := new(MockBookingService)
		mockService.On("ListUserBookings", mock.Anything, userID).Return([]domain.Booking(nil), errors.New("db error"))

		handler := NewBookingHandler(mockService)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/bookings/my", nil)
		c.Set("userID", userID)
		c.Set("role", api.UserRoleUser)

		handler.GetBookingsMy(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.INTERNALERROR, resp.Error.Code)
	})

	t.Run("недостаточно прав (не user)", func(t *testing.T) {
		handler := NewBookingHandler(nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/bookings/my", nil)
		c.Set("userID", userID)
		c.Set("role", api.UserRoleAdmin)

		handler.GetBookingsMy(c)

		assert.Equal(t, http.StatusForbidden, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.FORBIDDEN, resp.Error.Code)
	})
}

func TestBookingHandler_GetBookingsList(t *testing.T) {
	gin.SetMode(gin.TestMode)

	page := 1
	pageSize := 20
	expectedBookings := []domain.Booking{
		{ID: uuid.New()},
		{ID: uuid.New()},
	}
	total := 2

	t.Run("успешное получение", func(t *testing.T) {
		mockService := new(MockBookingService)
		mockService.On("ListAllBookings", mock.Anything, page, pageSize).Return(expectedBookings, total, nil)

		handler := NewBookingHandler(mockService)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/bookings/list?page=1&pageSize=20", nil)
		c.Set("role", api.UserRoleAdmin)

		handler.GetBookingsList(c, api.GetBookingsListParams{Page: &page, PageSize: &pageSize})

		assert.Equal(t, http.StatusOK, w.Code)
		var resp struct {
			Bookings   []api.Booking  `json:"bookings"`
			Pagination api.Pagination `json:"pagination"`
		}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Len(t, resp.Bookings, 2)
		assert.Equal(t, page, resp.Pagination.Page)
		assert.Equal(t, pageSize, resp.Pagination.PageSize)
		assert.Equal(t, total, resp.Pagination.Total)

		mockService.AssertExpectations(t)
	})

	t.Run("ошибка сервиса", func(t *testing.T) {
		mockService := new(MockBookingService)
		mockService.On("ListAllBookings", mock.Anything, page, pageSize).Return([]domain.Booking(nil), 0, errors.New("db error"))

		handler := NewBookingHandler(mockService)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/bookings/list?page=1&pageSize=20", nil)
		c.Set("role", api.UserRoleAdmin)

		handler.GetBookingsList(c, api.GetBookingsListParams{Page: &page, PageSize: &pageSize})

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.INTERNALERROR, resp.Error.Code)
	})

	t.Run("неверные параметры пагинации (нормализация)", func(t *testing.T) {
		mockService := new(MockBookingService)
		mockService.On("ListAllBookings", mock.Anything, 1, 20).Return([]domain.Booking{}, 0, nil)

		handler := NewBookingHandler(mockService)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/bookings/list?page=a&pageSize=b", nil)
		c.Set("role", api.UserRoleAdmin)

		handler.GetBookingsList(c, api.GetBookingsListParams{})

		assert.Equal(t, http.StatusOK, w.Code)

		var resp struct {
			Bookings   []api.Booking  `json:"bookings"`
			Pagination api.Pagination `json:"pagination"`
		}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, 1, resp.Pagination.Page)
		assert.Equal(t, 20, resp.Pagination.PageSize)

		mockService.AssertExpectations(t)
	})

	t.Run("недостаточно прав (не admin)", func(t *testing.T) {
		handler := NewBookingHandler(nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/bookings/list", nil)
		c.Set("role", api.UserRoleUser)

		handler.GetBookingsList(c, api.GetBookingsListParams{})

		assert.Equal(t, http.StatusForbidden, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.FORBIDDEN, resp.Error.Code)
	})
}
