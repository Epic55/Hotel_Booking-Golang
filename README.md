# Hotel Booking Microservice

A production-ready Go microservice for hotel room booking backed by **PostgreSQL**.

## Project Structure

```
hotel-booking/
├── cmd/server/main.go                  # Entrypoint, DB connection, router
├── internal/
│   ├── config/config.go                # Env-based config
│   ├── handler/handler.go              # HTTP handlers
│   ├── service/service.go              # Business logic
│   ├── repository/repository.go        # PostgreSQL via pgx/v5
│   ├── model/
│   │   ├── model.go                    # Domain types
│   │   └── errors.go                   # Domain errors
│   └── middleware/logger.go            # Structured request logging
├── migrations/001_init.sql             # Schema + seed data
├── pkg/response/response.go            # JSON helpers
├── Dockerfile
├── docker-compose.yml
└── .env.example
```

## Quickstart (Docker)

```bash
docker compose up --build
```

PostgreSQL starts first, runs the migration automatically, then the API connects on `:8080`.

## Quickstart (local)

```bash
# 1. Start Postgres
docker run -d --name pg \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=hotel_booking \
  -p 5432:5432 postgres:16-alpine

# 2. Run migration
psql -h localhost -U postgres -d hotel_booking -f migrations/001_init.sql

# 3. Run the server
cp .env.example .env
go mod tidy
go run ./cmd/server
```

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `DB_HOST` | `localhost` | Postgres host |
| `DB_PORT` | `5432` | Postgres port |
| `DB_USER` | `postgres` | Postgres user |
| `DB_PASSWORD` | `postgres` | Postgres password |
| `DB_NAME` | `hotel_booking` | Database name |
| `DB_SSLMODE` | `disable` | SSL mode |
| `SERVER_ADDR` | `:8080` | HTTP listen address |

## API Reference

### Hotels

| Method | Path | Description |
|---|---|---|
| GET | `/hotels` | List all hotels |
| GET | `/hotels/{hotelID}` | Get hotel details |

### Rooms

| Method | Path | Description |
|---|---|---|
| GET | `/hotels/rooms/available` | Find available rooms |
| GET | `/rooms/{roomID}` | Get room details |

**Available rooms query params:** `check_in`, `check_out` (YYYY-MM-DD), `type` (single/double/suite/penthouse), `capacity`

### Bookings

| Method | Path | Description |
|---|---|---|
| POST | `/bookings` | Create a booking |
| GET | `/bookings?email=` | List bookings by guest email |
| GET | `/bookings/{bookingID}` | Get booking details |
| DELETE | `/bookings/{bookingID}` | Cancel a booking |

## Example Requests

```bash
# Find available rooms in hotels
curl "http://localhost:8080/hotels/rooms/available?check_in=2026-08-01&check_out=2026-08-05"

# Book a room
curl -X POST http://localhost:8080/bookings \
  -H "Content-Type: application/json" \
  -d '{
    "hotel_id": "hotel-1",
    "room_id": "room-201",
    "check_in": "2026-08-01T00:00:00Z",
    "check_out": "2026-08-05T00:00:00Z",
    "guest": {
      "name": "Epic Mazur",
      "email": "epic@example.com",
      "phone": "+7-701-123-4567"
    }
  }'

# Cancel a booking
curl -X DELETE http://localhost:8080/bookings/{bookingID}

# Guest's booking history
curl "http://localhost:8080/bookings?email=aisha@example.com"
```