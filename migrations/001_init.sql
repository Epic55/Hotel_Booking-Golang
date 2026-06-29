-- 001_init.sql
-- Run this once against your PostgreSQL database to set up the schema.

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Hotels
CREATE TABLE IF NOT EXISTS hotels (
    id       TEXT PRIMARY KEY,
    name     TEXT        NOT NULL,
    location TEXT        NOT NULL,
    stars    SMALLINT    NOT NULL CHECK (stars BETWEEN 1 AND 5)
);

-- Rooms
CREATE TABLE IF NOT EXISTS rooms (
    id               TEXT PRIMARY KEY,
    hotel_id         TEXT           NOT NULL REFERENCES hotels(id),
    number           TEXT           NOT NULL,
    type             TEXT           NOT NULL,
    price_per_night  NUMERIC(10,2)  NOT NULL,
    capacity         SMALLINT       NOT NULL,
    amenities        TEXT[]         NOT NULL DEFAULT '{}',
    available        BOOLEAN        NOT NULL DEFAULT TRUE,
    UNIQUE (hotel_id, number)
);

-- Bookings
CREATE TABLE IF NOT EXISTS bookings (
    id           TEXT PRIMARY KEY,
    room_id      TEXT           NOT NULL REFERENCES rooms(id),
    hotel_id     TEXT           NOT NULL REFERENCES hotels(id),
    guest_name   TEXT           NOT NULL,
    guest_email  TEXT           NOT NULL,
    guest_phone  TEXT           NOT NULL DEFAULT '',
    check_in     TIMESTAMPTZ    NOT NULL,
    check_out    TIMESTAMPTZ    NOT NULL,
    nights       SMALLINT       NOT NULL,
    total_price  NUMERIC(10,2)  NOT NULL,
    status       TEXT           NOT NULL DEFAULT 'confirmed',
    created_at   TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    CHECK (check_out > check_in)
);

-- Index for fast availability queries
CREATE INDEX IF NOT EXISTS idx_bookings_room_dates
    ON bookings (room_id, check_in, check_out)
    WHERE status <> 'cancelled';

-- Index for guest lookups
CREATE INDEX IF NOT EXISTS idx_bookings_guest_email ON bookings (guest_email);

-- Seed data
INSERT INTO hotels (id, name, location, stars) VALUES
    ('hotel-1', 'The Grand Almaty', 'Almaty, Kazakhstan', 5),
    ('hotel-2', 'Silk Road Inn',    'Almaty, Kazakhstan', 4)
ON CONFLICT (id) DO NOTHING;

INSERT INTO rooms (id, hotel_id, number, type, price_per_night, capacity, amenities) VALUES
    ('room-101', 'hotel-1', '101', 'single', 120,  1, ARRAY['WiFi','TV','Air Conditioning']),
    ('room-201', 'hotel-1', '201', 'double', 200,  2, ARRAY['WiFi','TV','Mini Bar','Mountain View']),
    ('room-501', 'hotel-1', '501', 'suite',  450,  4, ARRAY['WiFi','TV','Jacuzzi','Living Room','City View']),
    ('room-102', 'hotel-2', '102', 'double', 150,  2, ARRAY['WiFi','TV'])
ON CONFLICT (id) DO NOTHING;
