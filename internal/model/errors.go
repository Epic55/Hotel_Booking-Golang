package model

import "errors"

var (
	ErrRoomNotFound     = errors.New("room not found")
	ErrHotelNotFound    = errors.New("hotel not found")
	ErrBookingNotFound  = errors.New("booking not found")
	ErrRoomNotAvailable = errors.New("room is not available for the selected dates")
	ErrMissingRoomID    = errors.New("room_id is required")
	ErrMissingHotelID   = errors.New("hotel_id is required")
	ErrMissingGuestInfo = errors.New("guest name and email are required")
	ErrMissingDates     = errors.New("check_in and check_out dates are required")
	ErrInvalidDateRange = errors.New("check_out must be after check_in")
	ErrCheckInInPast    = errors.New("check_in date cannot be in the past")
	ErrAlreadyCancelled = errors.New("booking is already cancelled")
)
