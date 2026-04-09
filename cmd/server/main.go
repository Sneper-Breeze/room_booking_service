package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/labstack/echo/v4"
	"room-booking/internal/config"
	"room-booking/internal/handler"
	"room-booking/internal/middleware"
	"room-booking/internal/service"
)

func main() {
	cfg := config.Load()

	var db *sqlx.DB
	var err error

	for i := 0; i < 30; i++ {
		db, err = sqlx.Connect("postgres", cfg.DatabaseURL)
		if err == nil {
			break
		}
		log.Printf("Waiting for database... (%d/30): %v", i+1, err)
		time.Sleep(1 * time.Second)
	}
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	log.Println("Connected to database")

	if err := runMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	log.Println("Migrations completed")

	conferenceService := service.NewMockConferenceService()

	e := echo.New()

	middleware.Setup(e, cfg.JWTSecret)
	handler.Setup(e, db, conferenceService)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Starting server on %s", addr)
	if err := e.Start(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func runMigrations(db *sqlx.DB) error {
	migration := `
	CREATE TABLE IF NOT EXISTS users (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		email VARCHAR(255) UNIQUE NOT NULL,
		password_hash VARCHAR(255),
		role VARCHAR(10) NOT NULL CHECK (role IN ('admin', 'user')),
		created_at TIMESTAMPTZ DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS rooms (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		description TEXT,
		capacity INTEGER,
		created_at TIMESTAMPTZ DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS schedules (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
		days_of_week INTEGER[] NOT NULL,
		start_time TIME NOT NULL,
		end_time TIME NOT NULL,
		created_at TIMESTAMPTZ DEFAULT NOW(),
		UNIQUE(room_id)
	);

	CREATE TABLE IF NOT EXISTS slots (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
		start_time TIMESTAMPTZ NOT NULL,
		end_time TIMESTAMPTZ NOT NULL,
		UNIQUE(room_id, start_time)
	);

	CREATE INDEX IF NOT EXISTS idx_slots_room_date ON slots(room_id, start_time);

	CREATE TABLE IF NOT EXISTS bookings (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		slot_id UUID NOT NULL REFERENCES slots(id) ON DELETE CASCADE,
		user_id UUID NOT NULL,
		status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'cancelled')),
		conference_link VARCHAR(512),
		created_at TIMESTAMPTZ DEFAULT NOW()
	);

	CREATE UNIQUE INDEX IF NOT EXISTS idx_bookings_active_slot ON bookings(slot_id) WHERE status = 'active';
	CREATE INDEX IF NOT EXISTS idx_bookings_user ON bookings(user_id, created_at);
	`

	statements := strings.Split(migration, ";")
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("failed to execute: %v", err)
		}
	}

	return nil
}
