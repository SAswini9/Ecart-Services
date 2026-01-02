package producthandler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"

	"github.com/gorilla/mux"
)

type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

var (
	Products = make(map[int]Product)
	nextID   = 1
	mu       sync.Mutex
)

type JSONResponse struct {
	Message  string    `json:"message,omitempty"`
	Error    string    `json:"error,omitempty"`
	Product  *Product  `json:"product,omitempty"`
	Products []Product `json:"products,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, resp JSONResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}
func CreateProductHandler(w http.ResponseWriter, r *http.Request) {
	var p Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Invalid JSON"})
		return
	}

	if p.Name == "" {
		writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Name is required"})
		return
	}
	if len(p.Name) > 100 {
		writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Name too long (max 100 characters)"})
		return
	}
	if p.Price < 0 {
		writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Price must be >= 0"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	p.ID = nextID
	nextID++
	Products[p.ID] = p
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}
func ReadAllProductsHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	var list []Product
	for _, p := range Products {

		list = append(list, p)
	}

	writeJSON(w, http.StatusOK, JSONResponse{Products: list})
}

func ReadProductHandler(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Invalid ID"})
		return
	}
	mu.Lock()
	defer mu.Unlock()

	p, exists := Products[id]
	if !exists {
		writeJSON(w, http.StatusNotFound, JSONResponse{Error: "Product not found"})
		return
	}
	writeJSON(w, http.StatusOK, JSONResponse{Product: &p})
}
func UpdateProductHandler(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Invalid ID"})
		return
	}
	var payload Product
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Invalid JSON format"})
		return
	}
	if payload.Name == "" {
		writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Name is required"})
		return
	}
	if len(payload.Name) > 100 {
		writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Name too long (max 100 characters)"})
		return
	}
	if payload.Price < 0 {
		writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Price must be >= 0"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	existing, exists := Products[id]
	if !exists {
		writeJSON(w, http.StatusNotFound, JSONResponse{Error: "Product not found"})
		return
	}
	existing.Name = payload.Name
	existing.Price = payload.Price
	Products[id] = existing
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(existing)
}
func PatchProductHandler(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Invalid ID"})
		return
	}
	var updates map[string]interface{}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&updates); err != nil {
		writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Invalid JSON"})
		return
	}
	mu.Lock()
	defer mu.Unlock()
	p, exists := Products[id]
	if !exists {
		writeJSON(w, http.StatusNotFound, JSONResponse{Error: "Product not found"})
		return
	}
	if v, ok := updates["name"]; ok {
		if name, ok2 := v.(string); ok2 {
			if name == "" {
				writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Name cannot be empty"})
				return
			}
			if len(name) > 100 {
				writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Name too long (max 100 characters)"})
				return
			}
			p.Name = name
		} else {
			writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Invalid type for name"})
			return
		}
	}
	if v, ok := updates["price"]; ok {

		if price, ok2 := v.(float64); ok2 {
			if price < 0 {
				writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Price must be >= 0"})
				return
			}
			p.Price = price
		} else {
			writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Invalid type for price"})
			return
		}
	}

	Products[id] = p
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func DeleteProductHandler(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, JSONResponse{Error: "Invalid ID"})
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if _, exists := Products[id]; !exists {
		writeJSON(w, http.StatusNotFound, JSONResponse{Error: "Product not found"})
		return
	}

	delete(Products, id)
	writeJSON(w, http.StatusOK, JSONResponse{Message: "Product deleted successfully"})
}
