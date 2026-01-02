package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func resetUsers() {
	Users = make(map[string]string)
}

func TestRegisterHandler_Success(t *testing.T) {
	resetUsers()

	body := `{"username":"aswini","password":"1234"}`
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	RegisterHandler(rr, req)

	if rr.Code != http.StatusOK && rr.Code != http.StatusCreated {
		t.Fatalf("expected 200 or 201, got %d", rr.Code)
	}
}

func TestRegisterHandler_InvalidJSON(t *testing.T) {
	resetUsers()

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString("{"))
	rr := httptest.NewRecorder()

	RegisterHandler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestRegisterHandler_EmptyFields(t *testing.T) {
	resetUsers()

	body := `{"username":"","password":""}`
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	RegisterHandler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestLoginHandler_Success(t *testing.T) {
	resetUsers()

	AddUser("aswini", "1234")

	body := `{"username":"aswini","password":"1234"}`
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	LoginHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp JSONResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response")
	}

	if resp.Token == "" {
		t.Fatalf("expected token, got empty")
	}
}

func TestLoginHandler_InvalidPassword(t *testing.T) {
	resetUsers()

	AddUser("aswini", "1234")

	body := `{"username":"aswini","password":"wrong"}`
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	LoginHandler(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
}

func TestLoginHandler_UserNotFound(t *testing.T) {
	resetUsers()

	body := `{"username":"unknown","password":"1234"}`
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	LoginHandler(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
}

func TestLoginHandler_InvalidJSON(t *testing.T) {
	resetUsers()

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString("{"))
	rr := httptest.NewRecorder()

	LoginHandler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}
