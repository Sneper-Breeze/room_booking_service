package handler

import (
	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"room-booking/internal/middleware"
	"room-booking/internal/service"
)

type Handler struct {
	roomService       *service.RoomService
	scheduleService   *service.ScheduleService
	slotService       *service.SlotService
	bookingService    *service.BookingService
	authService       *service.AuthService
	conferenceService service.ConferenceService
}

func Setup(e *echo.Echo, db *sqlx.DB, conferenceService service.ConferenceService) {
	h := NewHandler(db, conferenceService)
	SetupRoutes(e, h, "")
}

func NewHandler(db *sqlx.DB, conferenceService service.ConferenceService) *Handler {
	return &Handler{
		roomService:       service.NewRoomService(db),
		scheduleService:   service.NewScheduleService(db),
		slotService:       service.NewSlotService(db),
		bookingService:    service.NewBookingService(db, conferenceService),
		authService:       service.NewAuthService(db, "bmo-is-alive-123-xyz"),
		conferenceService: conferenceService,
	}
}

func SetupRoutes(e *echo.Echo, h *Handler, jwtSecret string) {
	e.GET("/_info", h.Info)
	e.POST("/dummyLogin", h.DummyLogin)
	e.POST("/register", h.Register)
	e.POST("/login", h.Login)

	if jwtSecret != "" {
		middleware.Setup(e, jwtSecret)
	}

	e.GET("/rooms/list", h.ListRooms, middleware.RequireAuth)
	e.POST("/rooms/create", h.CreateRoom, middleware.RequireAuth, middleware.RequireRole("admin"))
	e.POST("/rooms/:roomId/schedule/create", h.CreateSchedule, middleware.RequireAuth, middleware.RequireRole("admin"))
	e.GET("/rooms/:roomId/schedule", h.GetSchedule, middleware.RequireAuth)
	e.GET("/rooms/:roomId/slots/list", h.ListSlots, middleware.RequireAuth)
	e.POST("/bookings/create", h.CreateBooking, middleware.RequireAuth, middleware.RequireRole("user"))
	e.GET("/bookings/list", h.ListBookings, middleware.RequireAuth, middleware.RequireRole("admin"))
	e.GET("/bookings/my", h.MyBookings, middleware.RequireAuth, middleware.RequireRole("user"))
	e.POST("/bookings/:bookingId/cancel", h.CancelBooking, middleware.RequireAuth, middleware.RequireRole("user"))
}
