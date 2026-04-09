package config

import (
	"errors"
	"os"
	"strconv"
)

const (
	defaultPort                 string = "8080"
	defaultAdminMockID          string = "11111111-1111-1111-1111-111111111111"
	defaultUserMockID           string = "22222222-2222-2222-2222-222222222222"
	defaultScheduleDurationDays int    = 14
)

type Config struct {
	JWTSecret            string
	DBURL                string
	Port                 string
	AdminMockID          string
	UserMockID           string
	ScheduleDurationDays int
}

func Load() (*Config, error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET not set")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, errors.New("DATABASE_URL not set")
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
