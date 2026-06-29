package model

import (
	"time"
)

type RoomType string

const (
	RoomTypeSingle  RoomType = "single"
	RoomTypeDouble  RoomType = "double"
	RoomTypeSuite   RoomType = "suite"
	RoomTypePenthouse RoomType = "penthouse"
)

type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusConfirmed BookingStatus = "confirmed"
	BookingStatusCancelled BookingStatus = "cancelled"
)

type Hotel struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Location string `json:"location"`
	Stars    int    `json:"stars"`
}

type Room struct {
	ID          string   `json:"id"`
	HotelID     string   `json:"hotel_id"`
	Number      string   `json:"number"`
	Type        RoomType `json:"type"`
	PricePerNight float64 `json:"price_per_night"`
	Capacity    int      `json:"capacity"`
	Amenities   []string `json:"amenities"`
	Available   bool     `json:"available"`
}

type Guest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type Booking struct {
	ID          string        `json:"id"`
	RoomID      string        `json:"room_id"`
	HotelID     string        `json:"hotel_id"`
	Guest       Guest         `json:"guest"`
	CheckIn     time.Time     `json:"check_in"`
	CheckOut    time.Time     `json:"check_out"`
	Nights      int           `json:"nights"`
	TotalPrice  float64       `json:"total_price"`
	Status      BookingStatus `json:"status"`
	CreatedAt   time.Time     `json:"created_at"`
}

type CreateBookingRequest struct {
	RoomID   string    `json:"room_id"`
	HotelID  string    `json:"hotel_id"`
	Guest    Guest     `json:"guest"`
	CheckIn  time.Time `json:"check_in"`
	CheckOut time.Time `json:"check_out"`
}

func (r *CreateBookingRequest) Validate() error {
	if r.RoomID == "" {
		return ErrMissingRoomID
	}
	if r.HotelID == "" {
		return ErrMissingHotelID
	}
	if r.Guest.Name == "" || r.Guest.Email == "" {
		return ErrMissingGuestInfo
	}
	if r.CheckIn.IsZero() || r.CheckOut.IsZero() {
		return ErrMissingDates
	}
	if !r.CheckOut.After(r.CheckIn) {
		return ErrInvalidDateRange
	}
	if r.CheckIn.Before(time.Now().Truncate(24 * time.Hour)) {
		return ErrCheckInInPast
	}
	return nil
}

type AvailabilityQuery struct {
	HotelID  string
	CheckIn  time.Time
	CheckOut time.Time
	RoomType RoomType
	Capacity int
}
