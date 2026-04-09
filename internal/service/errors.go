package service

import "errors"

var (
	ErrRoomNotFound          = errors.New("room not found")
	ErrScheduleAlreadyExists = errors.New("schedule already exists")
	ErrSlotNotFound          = errors.New("slot not found")
	ErrSlotInPast            = errors.New("slot is in the past")
	ErrSlotAlreadyBooked     = errors.New("slot already booked")
	ErrBookingNotFound       = errors.New("booking not found")
	ErrForbidden             = errors.New("forbidden")
	ErrInvalidDaysOfWeek     = errors.New("invalid daysOfWeek")
	ErrEmailExists           = errors.New("email already registered")
	ErrInvalidCredentials    = errors.New("invalid credentials")
	ErrInvalidCapacity       = errors.New("capacity cannot be negative")
)
