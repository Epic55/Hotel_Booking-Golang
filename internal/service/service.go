package service

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"

	"github.com/example/hotel-booking/internal/model"
	"github.com/example/hotel-booking/internal/repository"
)

type Service struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListHotels(ctx context.Context) ([]*model.Hotel, error) {
	return s.repo.ListHotels(ctx)
}

func (s *Service) GetHotel(ctx context.Context, id string) (*model.Hotel, error) {
	return s.repo.GetHotel(ctx, id)
}

func (s *Service) GetRoom(ctx context.Context, id string) (*model.Room, error) {
	return s.repo.GetRoom(ctx, id)
}

func (s *Service) FindAvailableRooms(ctx context.Context, q model.AvailabilityQuery) ([]*model.Room, error) {
	return s.repo.FindAvailableRooms(ctx, q)
}

func (s *Service) CreateBooking(ctx context.Context, req *model.CreateBookingRequest) (*model.Booking, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	room, err := s.repo.GetRoom(ctx, req.RoomID)
	if err != nil {
		return nil, err
	}
	if room.HotelID != req.HotelID {
		return nil, model.ErrRoomNotFound
	}

	nights := nightsBetween(req.CheckIn, req.CheckOut)
	booking := &model.Booking{
		ID:         uuid.NewString(),
		RoomID:     req.RoomID,
		HotelID:    req.HotelID,
		Guest:      req.Guest,
		CheckIn:    req.CheckIn,
		CheckOut:   req.CheckOut,
		Nights:     nights,
		TotalPrice: float64(nights) * room.PricePerNight,
		Status:     model.BookingStatusConfirmed,
		CreatedAt:  time.Now(),
	}

	if err := s.repo.CreateBooking(ctx, booking); err != nil {
		return nil, err
	}
	return booking, nil
}

func (s *Service) GetBooking(ctx context.Context, id string) (*model.Booking, error) {
	return s.repo.GetBooking(ctx, id)
}

func (s *Service) CancelBooking(ctx context.Context, id string) (*model.Booking, error) {
	b, err := s.repo.GetBooking(ctx, id)
	if err != nil {
		return nil, err
	}
	if b.Status == model.BookingStatusCancelled {
		return nil, model.ErrAlreadyCancelled
	}
	if err := s.repo.UpdateBookingStatus(ctx, id, model.BookingStatusCancelled); err != nil {
		return nil, err
	}
	b.Status = model.BookingStatusCancelled
	return b, nil
}

func (s *Service) ListBookingsByEmail(ctx context.Context, email string) ([]*model.Booking, error) {
	return s.repo.ListBookingsByEmail(ctx, email)
}

func nightsBetween(checkIn, checkOut time.Time) int {
	diff := checkOut.Sub(checkIn)
	return int(math.Ceil(diff.Hours() / 24))
}
