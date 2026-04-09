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

type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) Register(ctx context.Context, email, password, role string) (*domain.User, error) {
	args := m.Called(ctx, email, password, role)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserService) Login(ctx context.Context, email, password string) (string, error) {
	args := m.Called(ctx, email, password)
	return args.String(0), args.Error(1)
}

func TestUserHandler_PostRegister(t *testing.T) {
	gin.SetMode(gin.TestMode)

	email := "test@example.com"
	password := "secret"
	role := "user"

	expectedUser := &domain.User{
		ID:    uuid.New(),
		Email: email,
		Role:  role,
	}

	t.Run("успешная регистрация", func(t *testing.T) {
		mockService := new(MockUserService)
		mockService.On("Register", mock.Anything, email, password, role).Return(expectedUser, nil)

		handler := NewUserHandler(mockService)

		body := map[string]any{
			"email":    email,
			"password": password,
			"role":     role,
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/register", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")

		handler.PostRegister(c)

		assert.Equal(t, http.StatusCreated, w.Code)
		var resp struct {
			User api.User `json:"user"`
		}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, expectedUser.ID, resp.User.Id)
		assert.Equal(t, expectedUser.Email, string(resp.User.Email))
		assert.Equal(t, api.UserRole(expectedUser.Role), resp.User.Role)

		mockService.AssertExpectations(t)
	})

	t.Run("email уже существует", func(t *testing.T) {
		mockService := new(MockUserService)
		mockService.On("Register", mock.Anything, email, password, role).Return(nil, service.ErrEmailExists)

		handler := NewUserHandler(mockService)

		body := map[string]any{
			"email":    email,
			"password": password,
			"role":     role,
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/register", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")

		handler.PostRegister(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.INVALIDREQUEST, resp.Error.Code)
		assert.Contains(t, resp.Error.Message, "email already taken")
	})

	t.Run("неверная роль", func(t *testing.T) {
		handler := NewUserHandler(nil)

		body := map[string]any{
			"email":    email,
			"password": password,
			"role":     "invalid",
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/register", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")

		handler.PostRegister(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.INVALIDREQUEST, resp.Error.Code)
		assert.Contains(t, resp.Error.Message, "role must be admin or user")
	})

	t.Run("внутренняя ошибка сервиса", func(t *testing.T) {
		mockService := new(MockUserService)
		mockService.On("Register", mock.Anything, email, password, role).Return(nil, errors.New("unexpected error"))

		handler := NewUserHandler(mockService)

		body := map[string]any{
			"email":    email,
			"password": password,
			"role":     role,
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/register", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")

		handler.PostRegister(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.INTERNALERROR, resp.Error.Code)
	})
}

func TestUserHandler_PostLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	email := "test@example.com"
	password := "secret"
	token := "jwt-token"

	t.Run("успешный логин", func(t *testing.T) {
		mockService := new(MockUserService)
		mockService.On("Login", mock.Anything, email, password).Return(token, nil)

		handler := NewUserHandler(mockService)

		body := map[string]any{
			"email":    email,
			"password": password,
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/login", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")

		handler.PostLogin(c)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp api.Token
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, token, resp.Token)

		mockService.AssertExpectations(t)
	})

	t.Run("неверные учётные данные", func(t *testing.T) {
		mockService := new(MockUserService)
		mockService.On("Login", mock.Anything, email, password).Return("", service.ErrInvalidCredentials)

		handler := NewUserHandler(mockService)

		body := map[string]any{
			"email":    email,
			"password": password,
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/login", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")

		handler.PostLogin(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.UNAUTHORIZED, resp.Error.Code)
		assert.Contains(t, resp.Error.Message, "invalid email or password")
	})

	t.Run("внутренняя ошибка сервиса", func(t *testing.T) {
		mockService := new(MockUserService)
		mockService.On("Login", mock.Anything, email, password).Return("", errors.New("unexpected error"))

		handler := NewUserHandler(mockService)

		body := map[string]any{
			"email":    email,
			"password": password,
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/login", bytes.NewReader(jsonBody))
		c.Request.Header.Set("Content-Type", "application/json")

		handler.PostLogin(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		var resp api.ErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, api.INTERNALERROR, resp.Error.Code)
	})
}
