package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestHello(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create a test router
	router := gin.New()
	router.GET("/api/hello", Hello)

	// Create a test request
	req, err := http.NewRequest(http.MethodGet, "/api/hello", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	// Create a response recorder
	w := httptest.NewRecorder()

	// Perform the request
	router.ServeHTTP(w, req)

	// Assert status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	// Assert content type
	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json; charset=utf-8" {
		t.Errorf("Expected Content-Type 'application/json; charset=utf-8', got '%s'", contentType)
	}

	// Parse response body
	var response HelloResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response body: %v", err)
	}

	// Assert message
	expectedMessage := "Hello, World!"
	if response.Message != expectedMessage {
		t.Errorf("Expected message '%s', got '%s'", expectedMessage, response.Message)
	}

	// Assert service name
	expectedService := "blog-service-api"
	if response.Service != expectedService {
		t.Errorf("Expected service '%s', got '%s'", expectedService, response.Service)
	}

	// Assert timestamp is valid RFC3339 format
	_, err = time.Parse(time.RFC3339, response.Timestamp)
	if err != nil {
		t.Errorf("Expected valid RFC3339 timestamp, got '%s': %v", response.Timestamp, err)
	}
}

func TestHelloResponseStructure(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create a test router
	router := gin.New()
	router.GET("/api/hello", Hello)

	// Create a test request
	req, err := http.NewRequest(http.MethodGet, "/api/hello", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	// Create a response recorder
	w := httptest.NewRecorder()

	// Perform the request
	router.ServeHTTP(w, req)

	// Parse response body
	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response body: %v", err)
	}

	// Assert required fields exist
	requiredFields := []string{"message", "timestamp", "service"}
	for _, field := range requiredFields {
		if _, exists := response[field]; !exists {
			t.Errorf("Expected response to contain field '%s'", field)
		}
	}

	// Assert field types
	if _, ok := response["message"].(string); !ok {
		t.Errorf("Expected 'message' to be a string")
	}

	if _, ok := response["timestamp"].(string); !ok {
		t.Errorf("Expected 'timestamp' to be a string")
	}

	if _, ok := response["service"].(string); !ok {
		t.Errorf("Expected 'service' to be a string")
	}
}
