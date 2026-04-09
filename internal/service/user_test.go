package service

import (
	"booking-service/internal/domain"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func TestUserService_Register(t *testing.T) {
	ctx := context.Background()
	email := "test@example.com"
	password := "secret"
	role := "user"

	t.Run("успешная регистрация", func(t *testing.T) {
		mockRepo := new(MockUserRepository)

		mockRepo.On("FindByEmail", ctx, email).Return(nil, nil)
		mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.User")).Return(nil)

		svc := NewUserService(mockRepo, "secret")
		user, err := svc.Register(ctx, email, password, role)

		require.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, email, user.Email)
		assert.Equal(t, role, user.Role)
		assert.NotEmpty(t, user.PasswordHash)
		assert.NotEqual(t, uuid.Nil, user.ID)

		err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
		assert.NoError(t, err)

		mockRepo.AssertExpectations(t)
	})

	t.Run("email уже существует", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		existingUser := &domain.User{Email: email}

		mockRepo.On("FindByEmail", ctx, email).Return(existingUser, nil)

		svc := NewUserService(mockRepo, "secret")
		user, err := svc.Register(ctx, email, password, role)

		assert.Error(t, err)
		assert.Nil(t, user)
		assert.ErrorIs(t, err, ErrEmailExists)

		mockRepo.AssertExpectations(t)
		mockRepo.AssertNotCalled(t, "Create")
	})

	t.Run("ошибка при поиске пользователя", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		dbErr := errors.New("db error")

		mockRepo.On("FindByEmail", ctx, email).Return(nil, dbErr)

		svc := NewUserService(mockRepo, "secret")
		user, err := svc.Register(ctx, email, password, role)

		assert.Error(t, err)
		assert.Nil(t, user)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("ошибка при создании пользователя", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		dbErr := errors.New("insert error")

		mockRepo.On("FindByEmail", ctx, email).Return(nil, nil)
		mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.User")).Return(dbErr)

		svc := NewUserService(mockRepo, "secret")
		user, err := svc.Register(ctx, email, password, role)

		assert.Error(t, err)
		assert.Nil(t, user)
		assert.ErrorIs(t, err, dbErr)
	})
}

func TestUserService_Login(t *testing.T) {
	ctx := context.Background()
	email := "test@example.com"
	password := "secret"
	jwtSecret := "test-secret"

	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	user := &domain.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: string(hashed),
		Role:         "user",
	}

	t.Run("успешный логин", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockRepo.On("FindByEmail", ctx, email).Return(user, nil)

		svc := NewUserService(mockRepo, jwtSecret)
		tokenString, err := svc.Login(ctx, email, password)

		require.NoError(t, err)
		assert.NotEmpty(t, tokenString)

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(jwtSecret), nil
		})
		require.NoError(t, err)
		assert.True(t, token.Valid)

		claims, ok := token.Claims.(jwt.MapClaims)
		assert.True(t, ok)
		assert.Equal(t, user.ID.String(), claims["user_id"])
		assert.Equal(t, user.Role, claims["role"])
		exp, ok := claims["exp"].(float64)
		assert.True(t, ok)
		assert.Greater(t, int64(exp), time.Now().Unix())

		mockRepo.AssertExpectations(t)
	})

	t.Run("пользователь не найден", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockRepo.On("FindByEmail", ctx, email).Return(nil, nil)

		svc := NewUserService(mockRepo, jwtSecret)
		token, err := svc.Login(ctx, email, password)

		assert.Error(t, err)
		assert.Empty(t, token)
		assert.ErrorIs(t, err, ErrInvalidCredentials)
	})

	t.Run("ошибка поиска пользователя", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		dbErr := errors.New("db error")
		mockRepo.On("FindByEmail", ctx, email).Return(nil, dbErr)

		svc := NewUserService(mockRepo, jwtSecret)
		token, err := svc.Login(ctx, email, password)

		assert.Error(t, err)
		assert.Empty(t, token)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("неверный пароль", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockRepo.On("FindByEmail", ctx, email).Return(user, nil)

		svc := NewUserService(mockRepo, jwtSecret)
		token, err := svc.Login(ctx, email, "wrong-password")

		assert.Error(t, err)
		assert.Empty(t, token)
		assert.ErrorIs(t, err, ErrInvalidCredentials)
	})
}
