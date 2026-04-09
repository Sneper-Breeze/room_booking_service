package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/labstack/echo/v4"
	"room-booking/internal/handler"
	"room-booking/internal/middleware"
	"room-booking/internal/service"
)

type TestApp struct {
	DB       *sqlx.DB
	Echo     *echo.Echo
	Handler  *handler.Handler
	Services *TestServices
}

type TestServices struct {
	ConferenceService *MockConferenceService
}

type MockConferenceService struct {
	Links      []string
	ShouldFail bool
	CallCount  int
}

func (m *MockConferenceService) CreateConferenceLink(ctx context.Context) (string, error) {
	m.CallCount++
	if m.ShouldFail {
		return "", service.ErrConferenceServiceUnavailable
	}
	linkID := uuid.New().String()[:8]
	link := "https://conf.example.com/" + linkID
	m.Links = append(m.Links, link)
	return link, nil
}

func SetupTestApp(t *testing.T) *TestApp {
	dbURL := getTestDBURL()
	db, err := sqlx.Connect("postgres", dbURL)
	if err != nil {
		t.Skipf("Skipping test: database not available: %v", err)
	}
	db.SetMaxOpenConns(5)

	runMigrations(db)
	cleanupDB(t, db)

	mockConf := &MockConferenceService{}

	e := echo.New()
	h := handler.NewHandler(db, mockConf)
	handler.SetupRoutes(e, h, "princess-bubblegum-sucks")

	return &TestApp{
		DB:      db,
		Echo:    e,
		Handler: h,
		Services: &TestServices{
			ConferenceService: mockConf,
		},
	}
}

func runMigrations(db *sqlx.DB) {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255),
			role VARCHAR(10) NOT NULL CHECK (role IN ('admin', 'user')),
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS rooms (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(255) NOT NULL,
			description TEXT,
			capacity INTEGER,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS schedules (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
			days_of_week INTEGER[] NOT NULL,
			start_time TIME NOT NULL,
			end_time TIME NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			UNIQUE(room_id)
		)`,
		`CREATE TABLE IF NOT EXISTS slots (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
			start_time TIMESTAMPTZ NOT NULL,
			end_time TIMESTAMPTZ NOT NULL,
			UNIQUE(room_id, start_time)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_slots_room_date ON slots(room_id, start_time)`,
		`CREATE TABLE IF NOT EXISTS bookings (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			slot_id UUID NOT NULL REFERENCES slots(id) ON DELETE CASCADE,
			user_id UUID NOT NULL,
			status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'cancelled')),
			conference_link VARCHAR(512),
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_bookings_active_slot ON bookings(slot_id) WHERE status = 'active'`,
		`CREATE INDEX IF NOT EXISTS idx_bookings_user ON bookings(user_id, created_at)`,
	}

	for _, m := range migrations {
		db.Exec(m)
	}
}

func getTestDBURL() string {
	return "postgres://postgres:postgres@postgres:5432/room_booking?sslmode=disable"
}

func cleanupDB(t *testing.T, db *sqlx.DB) {
	_, _ = db.Exec("TRUNCATE bookings CASCADE")
	_, _ = db.Exec("TRUNCATE slots CASCADE")
	_, _ = db.Exec("TRUNCATE schedules CASCADE")
	_, _ = db.Exec("TRUNCATE rooms CASCADE")
	_, _ = db.Exec("TRUNCATE users CASCADE")
}

func (a *TestApp) Close() {
	if a.DB != nil {
		a.DB.Close()
	}
}

func (a *TestApp) GetAdminToken() string {
	token, _ := middleware.GenerateTestToken(AdminUserID, "admin", "princess-bubblegum-sucks")
	return token
}

func (a *TestApp) GetUserToken() string {
	token, _ := middleware.GenerateTestToken(UserUserID, "user", "princess-bubblegum-sucks")
	return token
}

func (a *TestApp) NewUserToken() string {
	token, _ := middleware.GenerateTestToken(uuid.New(), "user", "princess-bubblegum-sucks")
	return token
}

func (a *TestApp) AdminRequest(method, path string, body string) *httptest.ResponseRecorder {
	return a.Request(method, path, body, a.GetAdminToken())
}

func (a *TestApp) UserRequest(method, path string, body string) *httptest.ResponseRecorder {
	return a.Request(method, path, body, a.GetUserToken())
}

func (a *TestApp) Request(method, path, body string, token string) *httptest.ResponseRecorder {
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	a.Echo.ServeHTTP(rec, req)
	return rec
}

var (
	AdminUserID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	UserUserID  = uuid.MustParse("00000000-0000-0000-0000-000000000002")
)
