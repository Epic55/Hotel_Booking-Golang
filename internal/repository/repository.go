package repository

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/example/hotel-booking/internal/model"
)

type Repository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// ── Hotels ────────────────────────────────────────────────────────────────────

func (r *Repository) GetHotel(ctx context.Context, id string) (*model.Hotel, error) {
	var h model.Hotel
	err := r.db.QueryRow(ctx,
		`SELECT id, name, location, stars FROM hotels WHERE id = $1`, id,
	).Scan(&h.ID, &h.Name, &h.Location, &h.Stars)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrHotelNotFound
	}
	return &h, err
}

func (r *Repository) ListHotels(ctx context.Context) ([]*model.Hotel, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name, location, stars FROM hotels ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hotels []*model.Hotel
	for rows.Next() {
		var h model.Hotel
		if err := rows.Scan(&h.ID, &h.Name, &h.Location, &h.Stars); err != nil {
			return nil, err
		}
		hotels = append(hotels, &h)
	}
	return hotels, rows.Err()
}

// ── Rooms ─────────────────────────────────────────────────────────────────────

func (r *Repository) GetRoom(ctx context.Context, id string) (*model.Room, error) {
	var room model.Room
	err := r.db.QueryRow(ctx,
		`SELECT id, hotel_id, number, type, price_per_night, capacity, amenities, available
		 FROM rooms WHERE id = $1`, id,
	).Scan(&room.ID, &room.HotelID, &room.Number, &room.Type,
		&room.PricePerNight, &room.Capacity, &room.Amenities, &room.Available)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrRoomNotFound
	}
	return &room, err
}

func (r *Repository) FindAvailableRooms(ctx context.Context, q model.AvailabilityQuery) ([]*model.Room, error) {
	// Verify hotel exists
	// var exists bool
	// if err := r.db.QueryRow(ctx,
	// 	`SELECT EXISTS(SELECT 1 FROM hotels WHERE id = $1)`, q.HotelID,
	// ).Scan(&exists); err != nil || !exists {
	// 	return nil, model.ErrHotelNotFound
	// }

	// query := `
	// 	SELECT r.id, r.hotel_id, r.number, r.type, r.price_per_night, r.capacity, r.amenities, r.available
	// 	FROM rooms r
	// 	WHERE r.hotel_id = $1
	// 	  AND r.available = TRUE
	// 	  AND ($2 = '' OR r.type = $2)
	// 	  AND ($3 = 0  OR r.capacity >= $3)
	// 	  AND NOT EXISTS (
	// 	      SELECT 1 FROM bookings b
	// 	      WHERE b.room_id   = r.id
	// 	        AND b.status   <> 'cancelled'
	// 	        AND b.check_in  < $5
	// 	        AND b.check_out > $4
	// 	  )
	// 	ORDER BY r.price_per_night`
	query := `
		SELECT r.id, r.hotel_id, r.number, r.type, r.price_per_night, r.capacity, r.amenities, r.available
		FROM rooms r
		WHERE r.available = TRUE
		  AND ($1 = '' OR r.type = $1)
		  AND ($2 = 0  OR r.capacity >= $2)
		  AND NOT EXISTS (
		      SELECT 1 FROM bookings b
		      WHERE b.room_id   = r.id
		        AND b.status   <> 'cancelled'
		        AND b.check_in  < $4
		        AND b.check_out > $3
		  )
		ORDER BY r.price_per_night`

	rows, err := r.db.Query(ctx, query, string(q.RoomType), q.Capacity, q.CheckIn, q.CheckOut)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []*model.Room
	for rows.Next() {
		var room model.Room
		if err := rows.Scan(&room.ID, &room.HotelID, &room.Number, &room.Type,
			&room.PricePerNight, &room.Capacity, &room.Amenities, &room.Available); err != nil {
			return nil, err
		}
		rooms = append(rooms, &room)
	}
	return rooms, rows.Err()
}

// ── Bookings ──────────────────────────────────────────────────────────────────

func (r *Repository) CreateBooking(ctx context.Context, b *model.Booking) error {
	// Use a serializable transaction to prevent double-booking races
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				slog.Error("rollback failed", "err", rbErr)
			}
		}
	}()

	// Check for overlapping bookings inside the transaction
	var conflict bool
	if err = tx.QueryRow(ctx, `
		SELECT EXISTS (
		    SELECT 1 FROM bookings
		    WHERE room_id   = $1
		      AND status   <> 'cancelled'
		      AND check_in  < $3
		      AND check_out > $2
		)`, b.RoomID, b.CheckIn, b.CheckOut,
	).Scan(&conflict); err != nil {
		return err
	}
	if conflict {
		_ = tx.Rollback(ctx)
		return model.ErrRoomNotAvailable
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO bookings
		    (id, room_id, hotel_id, guest_name, guest_email, guest_phone,
		     check_in, check_out, nights, total_price, status, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		b.ID, b.RoomID, b.HotelID,
		b.Guest.Name, b.Guest.Email, b.Guest.Phone,
		b.CheckIn, b.CheckOut, b.Nights, b.TotalPrice, b.Status, b.CreatedAt,
	)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repository) GetBooking(ctx context.Context, id string) (*model.Booking, error) {
	var b model.Booking
	err := r.db.QueryRow(ctx, `
		SELECT id, room_id, hotel_id,
		       guest_name, guest_email, guest_phone,
		       check_in, check_out, nights, total_price, status, created_at
		FROM bookings WHERE id = $1`, id,
	).Scan(
		&b.ID, &b.RoomID, &b.HotelID,
		&b.Guest.Name, &b.Guest.Email, &b.Guest.Phone,
		&b.CheckIn, &b.CheckOut, &b.Nights, &b.TotalPrice, &b.Status, &b.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrBookingNotFound
	}
	return &b, err
}

func (r *Repository) UpdateBookingStatus(ctx context.Context, id string, status model.BookingStatus) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE bookings SET status = $1 WHERE id = $2`, status, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return model.ErrBookingNotFound
	}
	return nil
}

func (r *Repository) ListBookingsByEmail(ctx context.Context, email string) ([]*model.Booking, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, room_id, hotel_id,
		       guest_name, guest_email, guest_phone,
		       check_in, check_out, nights, total_price, status, created_at
		FROM bookings WHERE guest_email = $1
		ORDER BY created_at DESC`, email)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []*model.Booking
	for rows.Next() {
		var b model.Booking
		if err := rows.Scan(
			&b.ID, &b.RoomID, &b.HotelID,
			&b.Guest.Name, &b.Guest.Email, &b.Guest.Phone,
			&b.CheckIn, &b.CheckOut, &b.Nights, &b.TotalPrice, &b.Status, &b.CreatedAt,
		); err != nil {
			return nil, err
		}
		bookings = append(bookings, &b)
	}
	return bookings, rows.Err()
}
