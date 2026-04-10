package config

import (
	"errors"
	"os"
	"strconv"
)

const (
	JwtSecret = "JWT_SECRET"

	defaultPort                 string = "8080" // Почему порт это строка? Лучше хотя бы int
	defaultAdminMockID          string = "11111111-1111-1111-1111-111111111111"
	defaultUserMockID           string = "22222222-2222-2222-2222-222222222222"
	defaultScheduleDurationDays int    = 14
)

var (
	JWTNotSet   = errors.New("JWT_SECRET not set")
	dbURLNotSet = errors.New("DATABASE_URL not set")
)

type Config struct {
	// Лучше сразу сохранять в том в чем будем использовать, а не в string всё
	JWTSecret            string // "github.com/golang-jwt/jwt/v5" jwt.Token
	DBURL                string
	Port                 string
	AdminMockID          string // uuid.UUID
	UserMockID           string // uuid.UUID
	ScheduleDurationDays int    // time.Duration
}

func Load() (*Config, error) {
	// Сомнительно в env можно чувствительные параметры передавать
	// Обычные конфиги, типо PORT лучше в .yaml, .toml и тд
	// Но в целом как удобно

	// Лучше так, потому что при желании где-то переиспользовать,
	// можно забыть переименовать
	// с остальными аналогично
	jwtSecret := os.Getenv(JwtSecret)
	if jwtSecret == "" {
		return nil, JWTNotSet
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, dbURLNotSet
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	adminMockID := os.Getenv("ADMIN_MOCK_ID")
	if adminMockID == "" {
		adminMockID = defaultAdminMockID
	}

	userMockID := os.Getenv("USER_MOCK_ID")
	if userMockID == "" {
		userMockID = defaultUserMockID
	}

	parsedSchedule := os.Getenv("SCHEDULE_DURATION_DAYS")
	scheduleDurationDays := defaultScheduleDurationDays
	if parsedSchedule != "" {
		val, err := strconv.Atoi(parsedSchedule)
		if err == nil && val > defaultScheduleDurationDays {
			scheduleDurationDays = val
		}
	}

	return &Config{
		JWTSecret:            jwtSecret,
		DBURL:                dbURL,
		Port:                 port,
		AdminMockID:          adminMockID,
		UserMockID:           userMockID,
		ScheduleDurationDays: scheduleDurationDays,
	}, nil
}
