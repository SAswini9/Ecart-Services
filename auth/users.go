package auth

import (
	"encoding/json"
	"net/http"
)

type Req struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

var Users = map[string]string{}

func AddUser(username, password string) {
	Users[username] = password
}
func ValidateUser(username, password string) bool {
	pass, exists := Users[username]
	if !exists {
		return false
	}
	return pass == password
}

type JSONResponse struct {
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
	Token   string `json:"token,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, resp JSONResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(resp)
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var req Req

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Invalid request payload"})
		return
	}

	if req.Username == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, JSONResponse{
			Error: "Username and password are required",
		})
		return
	}

	AddUser(req.Username, req.Password)

	writeJSON(w, http.StatusOK, JSONResponse{
		Message: "User registered successfully",
	})
}
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req Req
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {

		writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Invalid request payload"})
		return
	}

	if !ValidateUser(req.Username, req.Password) {

		writeJSON(w, http.StatusUnauthorized, JSONResponse{Error: "Invalid username or password"})
		return
	}

	token, err := GenerateToken(req.Username)
	if err != nil {

		writeJSON(w, http.StatusInternalServerError, JSONResponse{Error: "Unable to generate token"})
		return
	}

	writeJSON(w, http.StatusOK, JSONResponse{Token: token})
}
