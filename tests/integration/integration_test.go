package integration

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateRoomScheduleBooking(t *testing.T) {
	app := SetupTestApp(t)
	defer app.Close()

	t.Run("CreateRoom", func(t *testing.T) {
		resp := app.AdminRequest("POST", "/rooms/create", `{"name":"Test Room","capacity":10}`)
		if resp.Code != http.StatusCreated {
			t.Logf("Response body: %s", resp.Body.String())
		}
		assert.Equal(t, http.StatusCreated, resp.Code)

		var result map[string]interface{}
		err := json.Unmarshal(resp.Body.Bytes(), &result)
		assert.NoError(t, err)

		room := result["room"].(map[string]interface{})
		assert.NotEmpty(t, room["id"])
		assert.Equal(t, "Test Room", room["name"])
		assert.Equal(t, float64(10), room["capacity"])

		t.Logf("Created room: %v", room["id"])
	})

	t.Run("CreateSchedule", func(t *testing.T) {
		resp := app.AdminRequest("GET", "/rooms/list", "")
		assert.Equal(t, http.StatusOK, resp.Code)

		var roomsResult map[string]interface{}
		json.Unmarshal(resp.Body.Bytes(), &roomsResult)
		rooms := roomsResult["rooms"].([]interface{})
		assert.True(t, len(rooms) > 0)

		roomID := rooms[0].(map[string]interface{})["id"].(string)

		scheduleResp := app.AdminRequest("POST", "/rooms/"+roomID+"/schedule/create",
			`{"daysOfWeek":[1,2,3,4,5],"startTime":"09:00","endTime":"18:00"}`)
		assert.Equal(t, http.StatusCreated, scheduleResp.Code)

		var scheduleResult map[string]interface{}
		json.Unmarshal(scheduleResp.Body.Bytes(), &scheduleResult)
		schedule := scheduleResult["schedule"].(map[string]interface{})

		assert.Equal(t, roomID, schedule["roomId"])
		assert.Equal(t, []interface{}{float64(1), float64(2), float64(3), float64(4), float64(5)},
			schedule["daysOfWeek"])
		assert.Equal(t, "09:00", schedule["startTime"])
		assert.Equal(t, "18:00", schedule["endTime"])

		t.Logf("Created schedule for room: %s", roomID)
	})

	t.Run("ListSlots", func(t *testing.T) {
		resp := app.AdminRequest("GET", "/rooms/list", "")
		var roomsResult map[string]interface{}
		json.Unmarshal(resp.Body.Bytes(), &roomsResult)
		rooms := roomsResult["rooms"].([]interface{})
		roomID := rooms[0].(map[string]interface{})["id"].(string)

		slotsResp := app.UserRequest("GET", "/rooms/"+roomID+"/slots/list?date=2026-04-06", "")
		assert.Equal(t, http.StatusOK, slotsResp.Code)

		var slotsResult map[string]interface{}
		json.Unmarshal(slotsResp.Body.Bytes(), &slotsResult)
		slots := slotsResult["slots"].([]interface{})

		assert.Equal(t, 18, len(slots))
		t.Logf("Found %d available slots", len(slots))
	})

	t.Run("CreateBooking", func(t *testing.T) {
		resp := app.AdminRequest("GET", "/rooms/list", "")
		var roomsResult map[string]interface{}
		json.Unmarshal(resp.Body.Bytes(), &roomsResult)
		rooms := roomsResult["rooms"].([]interface{})
		roomID := rooms[0].(map[string]interface{})["id"].(string)

		slotsResp := app.UserRequest("GET", "/rooms/"+roomID+"/slots/list?date=2026-04-06", "")
		var slotsResult map[string]interface{}
		json.Unmarshal(slotsResp.Body.Bytes(), &slotsResult)
		slots := slotsResult["slots"].([]interface{})
		slotID := slots[0].(map[string]interface{})["id"].(string)

		bookingResp := app.UserRequest("POST", "/bookings/create",
			`{"slotId":"`+slotID+`"}`)
		assert.Equal(t, http.StatusCreated, bookingResp.Code)

		var bookingResult map[string]interface{}
		json.Unmarshal(bookingResp.Body.Bytes(), &bookingResult)
		booking := bookingResult["booking"].(map[string]interface{})

		assert.NotEmpty(t, booking["id"])
		assert.Equal(t, slotID, booking["slotId"])
		assert.Equal(t, "active", booking["status"])

		t.Logf("Created booking: %s", booking["id"])
	})
}

func TestSchedules(t *testing.T) {
	app := SetupTestApp(t)
	defer app.Close()

	t.Run("GetSchedule", func(t *testing.T) {
		createRoomAndSchedule(t, app)
		roomID := getFirstRoomID(t, app)

		resp := app.AdminRequest("GET", "/rooms/"+roomID+"/schedule", "")
		assert.Equal(t, http.StatusOK, resp.Code)

		var result map[string]interface{}
		err := json.Unmarshal(resp.Body.Bytes(), &result)
		assert.NoError(t, err)

		schedule := result["schedule"].(map[string]interface{})
		assert.Equal(t, roomID, schedule["roomId"])
		assert.Equal(t, []interface{}{float64(1), float64(2), float64(3), float64(4), float64(5)},
			schedule["daysOfWeek"])
	})

	t.Run("GetScheduleEmpty", func(t *testing.T) {
		resp := app.AdminRequest("POST", "/rooms/create", `{"name":"Room Without Schedule"}`)
		var result map[string]interface{}
		json.Unmarshal(resp.Body.Bytes(), &result)
		roomID := result["room"].(map[string]interface{})["id"].(string)

		resp = app.AdminRequest("GET", "/rooms/"+roomID+"/schedule", "")
		assert.Equal(t, http.StatusNotFound, resp.Code)
	})
}

func TestCancelBooking(t *testing.T) {
	app := SetupTestApp(t)
	defer app.Close()

	createRoomAndSchedule(t, app)

	roomID := getFirstRoomID(t, app)
	slotsResp := app.UserRequest("GET", "/rooms/"+roomID+"/slots/list?date=2026-04-06", "")
	var slotsResult map[string]interface{}
	json.Unmarshal(slotsResp.Body.Bytes(), &slotsResult)
	slots := slotsResult["slots"].([]interface{})
	slotID := slots[0].(map[string]interface{})["id"].(string)

	bookingResp := app.UserRequest("POST", "/bookings/create",
		`{"slotId":"`+slotID+`"}`)
	var bookingResult map[string]interface{}
	json.Unmarshal(bookingResp.Body.Bytes(), &bookingResult)
	bookingID := bookingResult["booking"].(map[string]interface{})["id"].(string)

	t.Run("CancelBooking_Success", func(t *testing.T) {
		cancelResp := app.UserRequest("POST", "/bookings/"+bookingID+"/cancel", "")
		assert.Equal(t, http.StatusOK, cancelResp.Code)

		var cancelResult map[string]interface{}
		json.Unmarshal(cancelResp.Body.Bytes(), &cancelResult)
		booking := cancelResult["booking"].(map[string]interface{})

		assert.Equal(t, "cancelled", booking["status"])
	})

	t.Run("CancelBooking_Idempotent", func(t *testing.T) {
		cancelResp := app.UserRequest("POST", "/bookings/"+bookingID+"/cancel", "")
		assert.Equal(t, http.StatusOK, cancelResp.Code)

		var cancelResult map[string]interface{}
		json.Unmarshal(cancelResp.Body.Bytes(), &cancelResult)
		booking := cancelResult["booking"].(map[string]interface{})
		assert.Equal(t, "cancelled", booking["status"])
	})

	t.Run("CancelBooking_NotFound", func(t *testing.T) {
		resp := app.UserRequest("POST", "/bookings/11111111-1111-1111-1111-111111111111/cancel", "")
		assert.True(t, resp.Code == http.StatusNotFound || resp.Code == http.StatusBadRequest)
	})
}

func TestAuth(t *testing.T) {
	app := SetupTestApp(t)
	defer app.Close()

	t.Run("DummyLogin_Admin", func(t *testing.T) {
		resp := app.Request("POST", "/dummyLogin", `{"role":"admin"}`, "")
		assert.Equal(t, http.StatusOK, resp.Code)

		var result map[string]string
		json.Unmarshal(resp.Body.Bytes(), &result)
		assert.NotEmpty(t, result["token"])
	})

	t.Run("DummyLogin_User", func(t *testing.T) {
		resp := app.Request("POST", "/dummyLogin", `{"role":"user"}`, "")
		assert.Equal(t, http.StatusOK, resp.Code)

		var result map[string]string
		json.Unmarshal(resp.Body.Bytes(), &result)
		assert.NotEmpty(t, result["token"])
	})

	t.Run("DummyLogin_InvalidRole", func(t *testing.T) {
		resp := app.Request("POST", "/dummyLogin", `{"role":"invalid"}`, "")
		assert.Equal(t, http.StatusBadRequest, resp.Code)
	})

	t.Run("Register", func(t *testing.T) {
		email := "newuser@example.com"
		resp := app.Request("POST", "/register",
			`{"email":"`+email+`","password":"secret123","role":"user"}`, "")
		assert.Equal(t, http.StatusCreated, resp.Code)

		var result map[string]interface{}
		json.Unmarshal(resp.Body.Bytes(), &result)
		user := result["user"].(map[string]interface{})
		assert.Equal(t, email, user["email"])
		assert.Equal(t, "user", user["role"])
	})

	t.Run("Register_DuplicateEmail", func(t *testing.T) {
		email := "duplicate@example.com"
		app.Request("POST", "/register",
			`{"email":"`+email+`","password":"secret123","role":"user"}`, "")

		resp := app.Request("POST", "/register",
			`{"email":"`+email+`","password":"secret123","role":"user"}`, "")
		assert.Equal(t, http.StatusBadRequest, resp.Code)
	})

	t.Run("Login", func(t *testing.T) {
		email := "logintest@example.com"
		app.Request("POST", "/register",
			`{"email":"`+email+`","password":"secret123","role":"user"}`, "")

		resp := app.Request("POST", "/login",
			`{"email":"`+email+`","password":"secret123"}`, "")
		assert.Equal(t, http.StatusOK, resp.Code)

		var result map[string]string
		json.Unmarshal(resp.Body.Bytes(), &result)
		assert.NotEmpty(t, result["token"])
	})

	t.Run("Login_WrongPassword", func(t *testing.T) {
		email := "wrongpasstest@example.com"
		app.Request("POST", "/register",
			`{"email":"`+email+`","password":"secret123","role":"user"}`, "")

		resp := app.Request("POST", "/login",
			`{"email":"`+email+`","password":"wrongpassword"}`, "")
		assert.Equal(t, http.StatusUnauthorized, resp.Code)
	})
}

func TestRooms(t *testing.T) {
	app := SetupTestApp(t)
	defer app.Close()

	t.Run("ListRooms_Empty", func(t *testing.T) {
		resp := app.AdminRequest("GET", "/rooms/list", "")
		assert.Equal(t, http.StatusOK, resp.Code)

		var result map[string]interface{}
		json.Unmarshal(resp.Body.Bytes(), &result)
		_, hasRooms := result["rooms"]
		assert.True(t, hasRooms)
	})

	t.Run("CreateRoom_Admin", func(t *testing.T) {
		resp := app.AdminRequest("POST", "/rooms/create", `{"name":"Admin Room"}`)
		assert.Equal(t, http.StatusCreated, resp.Code)
	})

	t.Run("CreateRoom_UserForbidden", func(t *testing.T) {
		resp := app.UserRequest("POST", "/rooms/create", `{"name":"User Room"}`)
		assert.Equal(t, http.StatusForbidden, resp.Code)
	})

	t.Run("CreateRoom_Unauthorized", func(t *testing.T) {
		resp := app.Request("POST", "/rooms/create", `{"name":"No Auth Room"}`, "")
		assert.Equal(t, http.StatusUnauthorized, resp.Code)
	})
}

func TestBookings(t *testing.T) {
	app := SetupTestApp(t)
	defer app.Close()

	createRoomAndSchedule(t, app)
	roomID := getFirstRoomID(t, app)
	slotsResp := app.UserRequest("GET", "/rooms/"+roomID+"/slots/list?date=2026-04-06", "")
	var slotsResult map[string]interface{}
	json.Unmarshal(slotsResp.Body.Bytes(), &slotsResult)
	slots := slotsResult["slots"].([]interface{})
	slotID := slots[0].(map[string]interface{})["id"].(string)

	t.Run("CreateBooking_Success", func(t *testing.T) {
		resp := app.UserRequest("POST", "/bookings/create", `{"slotId":"`+slotID+`"}`)
		assert.Equal(t, http.StatusCreated, resp.Code)
	})

	t.Run("CreateBooking_AdminForbidden", func(t *testing.T) {
		resp := app.AdminRequest("POST", "/bookings/create", `{"slotId":"`+slotID+`"}`)
		assert.Equal(t, http.StatusForbidden, resp.Code)
	})

	t.Run("CreateBooking_SlotAlreadyBooked", func(t *testing.T) {
		resp := app.UserRequest("POST", "/bookings/create", `{"slotId":"`+slotID+`"}`)
		assert.Equal(t, http.StatusConflict, resp.Code)
	})

	t.Run("CreateBooking_WithConferenceLink", func(t *testing.T) {
		slotID2 := slots[1].(map[string]interface{})["id"].(string)
		resp := app.UserRequest("POST", "/bookings/create",
			`{"slotId":"`+slotID2+`","createConferenceLink":true}`)
		assert.Equal(t, http.StatusCreated, resp.Code)

		var result map[string]interface{}
		json.Unmarshal(resp.Body.Bytes(), &result)
		booking := result["booking"].(map[string]interface{})

		assert.NotNil(t, booking["conferenceLink"])
		assert.Contains(t, booking["conferenceLink"], "https://conf.example.com/")
	})

	t.Run("MyBookings", func(t *testing.T) {
		resp := app.UserRequest("GET", "/bookings/my", "")
		assert.Equal(t, http.StatusOK, resp.Code)

		var result map[string]interface{}
		json.Unmarshal(resp.Body.Bytes(), &result)
		assert.NotNil(t, result["bookings"])
	})

	t.Run("ListBookings_Admin", func(t *testing.T) {
		resp := app.AdminRequest("GET", "/bookings/list", "")
		assert.Equal(t, http.StatusOK, resp.Code)

		var result map[string]interface{}
		json.Unmarshal(resp.Body.Bytes(), &result)
		assert.NotNil(t, result["bookings"])
		assert.NotNil(t, result["pagination"])
	})
}

func TestSlots(t *testing.T) {
	app := SetupTestApp(t)
	defer app.Close()

	t.Run("ListSlots_NoSchedule", func(t *testing.T) {
		resp := app.AdminRequest("POST", "/rooms/create", `{"name":"No Schedule Room"}`)
		var roomResult map[string]interface{}
		json.Unmarshal(resp.Body.Bytes(), &roomResult)
		roomID := roomResult["room"].(map[string]interface{})["id"].(string)

		slotsResp := app.UserRequest("GET", "/rooms/"+roomID+"/slots/list?date=2026-04-06", "")
		assert.Equal(t, http.StatusOK, slotsResp.Code)

		var slotsResult map[string]interface{}
		json.Unmarshal(slotsResp.Body.Bytes(), &slotsResult)
		slots := slotsResult["slots"].([]interface{})
		assert.Equal(t, 0, len(slots))
	})

	t.Run("ListSlots_WrongDay", func(t *testing.T) {
		createRoomAndSchedule(t, app)
		roomID := getFirstRoomID(t, app)

		slotsResp := app.UserRequest("GET", "/rooms/"+roomID+"/slots/list?date=2026-04-05", "")
		assert.Equal(t, http.StatusOK, slotsResp.Code)

		var slotsResult map[string]interface{}
		json.Unmarshal(slotsResp.Body.Bytes(), &slotsResult)
		slots := slotsResult["slots"].([]interface{})
		assert.Equal(t, 0, len(slots))
	})

	t.Run("ListSlots_MissingDate", func(t *testing.T) {
		roomID := getFirstRoomID(t, app)
		resp := app.UserRequest("GET", "/rooms/"+roomID+"/slots/list", "")
		assert.Equal(t, http.StatusBadRequest, resp.Code)
	})

	t.Run("ListSlots_RoomNotFound", func(t *testing.T) {
		resp := app.UserRequest("GET",
			"/rooms/11111111-1111-1111-1111-111111111111/slots/list?date=2026-04-06", "")
		assert.Equal(t, http.StatusNotFound, resp.Code)
	})
}

func createRoomAndSchedule(t *testing.T, app *TestApp) {
	resp := app.AdminRequest("POST", "/rooms/create", `{"name":"Test Room","capacity":10}`)
	if resp.Code != http.StatusCreated {
		t.Fatalf("Failed to create room: %s", resp.Body.String())
	}

	var roomResult map[string]interface{}
	json.Unmarshal(resp.Body.Bytes(), &roomResult)
	roomID := roomResult["room"].(map[string]interface{})["id"].(string)

	app.AdminRequest("POST", "/rooms/"+roomID+"/schedule/create",
		`{"daysOfWeek":[1,2,3,4,5],"startTime":"09:00","endTime":"18:00"}`)
}

func getFirstRoomID(t *testing.T, app *TestApp) string {
	resp := app.AdminRequest("GET", "/rooms/list", "")
	var result map[string]interface{}
	json.Unmarshal(resp.Body.Bytes(), &result)
	rooms := result["rooms"].([]interface{})
	if len(rooms) == 0 {
		t.Fatal("No rooms found")
	}
	return rooms[0].(map[string]interface{})["id"].(string)
}
