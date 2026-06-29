package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/example/hotel-booking/internal/model"
	"github.com/example/hotel-booking/internal/service"
	"github.com/example/hotel-booking/pkg/response"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// GET /hotels
func (h *Handler) ListHotels(w http.ResponseWriter, r *http.Request) {
	hotels, err := h.svc.ListHotels(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err)
		return
	}
	response.JSON(w, http.StatusOK, hotels)
}

// GET /hotels/{hotelID}
func (h *Handler) GetHotel(w http.ResponseWriter, r *http.Request) {
	hotel, err := h.svc.GetHotel(r.Context(), chi.URLParam(r, "hotelID"))
	if err != nil {
		response.Error(w, domainStatus(err), err)
		return
	}
	response.JSON(w, http.StatusOK, hotel)
}

// GET /hotels/{hotelID}/rooms/available?check_in=&check_out=&type=&capacity=
func (h *Handler) FindAvailableRooms(w http.ResponseWriter, r *http.Request) {
	q := model.AvailabilityQuery{} //HotelID: chi.URLParam(r, "hotelID")

	checkIn, err := parseDate(r.URL.Query().Get("check_in"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, errors.New("invalid check_in date, use YYYY-MM-DD"))
		return
	}
	checkOut, err := parseDate(r.URL.Query().Get("check_out"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, errors.New("invalid check_out date, use YYYY-MM-DD"))
		return
	}
	q.CheckIn = checkIn
	q.CheckOut = checkOut

	if rt := r.URL.Query().Get("type"); rt != "" {
		q.RoomType = model.RoomType(rt)
	}

	rooms, err := h.svc.FindAvailableRooms(r.Context(), q)
	if err != nil {
		response.Error(w, domainStatus(err), err)
		return
	}
	response.JSON(w, http.StatusOK, rooms)
}

// GET /rooms/{roomID}
func (h *Handler) GetRoom(w http.ResponseWriter, r *http.Request) {
	room, err := h.svc.GetRoom(r.Context(), chi.URLParam(r, "roomID"))
	if err != nil {
		response.Error(w, domainStatus(err), err)
		return
	}
	response.JSON(w, http.StatusOK, room)
}

// POST /bookings
func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	var req model.CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, errors.New("invalid request body"))
		return
	}

	booking, err := h.svc.CreateBooking(r.Context(), &req)
	if err != nil {
		response.Error(w, domainStatus(err), err)
		return
	}
	response.JSON(w, http.StatusCreated, booking)
}

// GET /bookings/{bookingID}
func (h *Handler) GetBooking(w http.ResponseWriter, r *http.Request) {
	booking, err := h.svc.GetBooking(r.Context(), chi.URLParam(r, "bookingID"))
	if err != nil {
		response.Error(w, domainStatus(err), err)
		return
	}
	response.JSON(w, http.StatusOK, booking)
}

// DELETE /bookings/{bookingID}
func (h *Handler) CancelBooking(w http.ResponseWriter, r *http.Request) {
	booking, err := h.svc.CancelBooking(r.Context(), chi.URLParam(r, "bookingID"))
	if err != nil {
		response.Error(w, domainStatus(err), err)
		return
	}
	response.JSON(w, http.StatusOK, booking)
}

// GET /bookings?email=
func (h *Handler) ListBookings(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")
	if email == "" {
		response.Error(w, http.StatusBadRequest, errors.New("email query param is required"))
		return
	}
	bookings, err := h.svc.ListBookingsByEmail(r.Context(), email)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err)
		return
	}
	response.JSON(w, http.StatusOK, bookings)
}

func parseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

func domainStatus(err error) int {
	switch {
	case errors.Is(err, model.ErrRoomNotFound),
		errors.Is(err, model.ErrHotelNotFound),
		errors.Is(err, model.ErrBookingNotFound):
		return http.StatusNotFound
	case errors.Is(err, model.ErrRoomNotAvailable),
		errors.Is(err, model.ErrAlreadyCancelled):
		return http.StatusConflict
	case errors.Is(err, model.ErrMissingRoomID),
		errors.Is(err, model.ErrMissingHotelID),
		errors.Is(err, model.ErrMissingGuestInfo),
		errors.Is(err, model.ErrMissingDates),
		errors.Is(err, model.ErrInvalidDateRange),
		errors.Is(err, model.ErrCheckInInPast):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
