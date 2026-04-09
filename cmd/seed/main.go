package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type TokenResponse struct {
	Token string `json:"token"`
}

type RoomResponse struct {
	Room struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"room"`
}

func main() {
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	fmt.Println("=== Room Booking Service - Test Data Seeder ===")

	time.Sleep(2 * time.Second)

	fmt.Println("Getting admin token...")
	token, err := getAdminToken(baseURL)
	if err != nil {
		fmt.Printf("Error getting token: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Creating test room...")
	roomID, err := createRoom(baseURL, token)
	if err != nil {
		fmt.Printf("Error creating room: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Creating schedule...")
	err = createSchedule(baseURL, token, roomID)
	if err != nil {
		fmt.Printf("Error creating schedule: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("")
	fmt.Println("=== Test Data Created ===")
	fmt.Printf("Room ID: %s\n", roomID)
	fmt.Println("")
	fmt.Println("Run load test:")
	fmt.Printf("  hey -n 3000 -c 100 '%s/rooms/%s/slots/list?date=2024-06-10'\n", baseURL, roomID)
	fmt.Println("")
}

func getAdminToken(baseURL string) (string, error) {
	body := []byte(`{"role":"admin"}`)
	resp, err := http.Post(baseURL+"/dummyLogin", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status code: %d", resp.StatusCode)
	}

	data, _ := io.ReadAll(resp.Body)
	var result TokenResponse
	json.Unmarshal(data, &result)
	return result.Token, nil
}

func createRoom(baseURL, token string) (string, error) {
	body := []byte(`{"name":"Load Test Room","capacity":10}`)
	req, _ := http.NewRequest("POST", baseURL+"/rooms/create", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("status code: %d", resp.StatusCode)
	}

	data, _ := io.ReadAll(resp.Body)
	var result RoomResponse
	json.Unmarshal(data, &result)
	return result.Room.ID, nil
}

func createSchedule(baseURL, token, roomID string) error {
	body := []byte(`{"daysOfWeek":[1,2,3,4,5],"startTime":"09:00","endTime":"18:00"}`)
	url := fmt.Sprintf("%s/rooms/%s/schedule/create", baseURL, roomID)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("status code: %d", resp.StatusCode)
	}

	return nil
}
