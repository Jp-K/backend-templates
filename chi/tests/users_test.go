package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"chi-app/internal/handlers"
	"chi-app/internal/models"
	"chi-app/internal/repositories"
	"chi-app/internal/router"
	"chi-app/internal/schemas"
	"chi-app/internal/services"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}
	db.AutoMigrate(&models.User{})
	return db
}

func TestCreateUser(t *testing.T) {
	db := setupTestDB(t)
	r := router.Setup(db)

	payload := schemas.UserCreate{
		Email:    "test@example.com",
		FullName: "Test User",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	var response schemas.UserRead
	json.NewDecoder(rec.Body).Decode(&response)

	if response.Email != payload.Email {
		t.Errorf("Expected email %s, got %s", payload.Email, response.Email)
	}
}

func TestListUsers(t *testing.T) {
	db := setupTestDB(t)
	r := router.Setup(db)

	// Create a user first
	repo := repositories.NewUserRepository(db)
	service := services.NewUserService(repo)
	service.CreateUser(schemas.UserCreate{Email: "list@example.com", FullName: "List User"})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var response []schemas.UserRead
	json.NewDecoder(rec.Body).Decode(&response)

	if len(response) != 1 {
		t.Errorf("Expected 1 user, got %d", len(response))
	}
}

func TestCreateUserDuplicateEmail(t *testing.T) {
	db := setupTestDB(t)
	r := router.Setup(db)

	payload := schemas.UserCreate{
		Email:    "duplicate@example.com",
		FullName: "First User",
	}
	body, _ := json.Marshal(payload)

	// Create first user
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("Expected status %d for first user, got %d", http.StatusCreated, rec.Code)
	}

	// Try to create second user with same email
	body, _ = json.Marshal(payload)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/users/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d for duplicate email, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateUserInvalidEmail(t *testing.T) {
	db := setupTestDB(t)
	r := router.Setup(db)

	payload := map[string]string{
		"email":     "invalid-email",
		"full_name": "Test User",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d for invalid email, got %d", http.StatusBadRequest, rec.Code)
	}
}

// Helper to avoid unused import warning in handlers
var _ = handlers.NewUserHandler
