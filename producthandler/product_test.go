package producthandler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func resetState() {
	mu.Lock()
	defer mu.Unlock()
	Products = make(map[int]Product)
	nextID = 1
}

func TestCreateProduct_Success(t *testing.T) {
	resetState()

	body := `{"name":"Laptop","price":50000}`
	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	CreateProductHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}

func TestCreateProduct_InvalidJSON(t *testing.T) {
	resetState()

	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString("{"))
	rr := httptest.NewRecorder()

	CreateProductHandler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestCreateProduct_EmptyName(t *testing.T) {
	resetState()

	body := `{"name":"","price":100}`
	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	CreateProductHandler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestCreateProduct_NegativePrice(t *testing.T) {
	resetState()

	body := `{"name":"TV","price":-1}`
	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	CreateProductHandler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}
func TestReadAllProducts(t *testing.T) {
	resetState()

	Products[1] = Product{ID: 1, Name: "Phone", Price: 20000}

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	rr := httptest.NewRecorder()

	ReadAllProductsHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}

func TestReadProduct_Success(t *testing.T) {
	resetState()

	Products[1] = Product{ID: 1, Name: "Book", Price: 500}

	req := httptest.NewRequest(http.MethodGet, "/products/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rr := httptest.NewRecorder()

	ReadProductHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}

func TestReadProduct_NotFound(t *testing.T) {
	resetState()

	req := httptest.NewRequest(http.MethodGet, "/products/99", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "99"})
	rr := httptest.NewRecorder()

	ReadProductHandler(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}

func TestUpdateProduct_Success(t *testing.T) {
	resetState()

	Products[1] = Product{ID: 1, Name: "Old", Price: 100}

	body := `{"name":"New","price":200}`
	req := httptest.NewRequest(http.MethodPut, "/products/1", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rr := httptest.NewRecorder()

	UpdateProductHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}

func TestUpdateProduct_NotFound(t *testing.T) {
	resetState()

	body := `{"name":"New","price":200}`
	req := httptest.NewRequest(http.MethodPut, "/products/1", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rr := httptest.NewRecorder()

	UpdateProductHandler(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}

func TestPatchProduct_Success(t *testing.T) {
	resetState()

	Products[1] = Product{ID: 1, Name: "Pen", Price: 10}

	patch := map[string]interface{}{"price": 20}
	data, _ := json.Marshal(patch)

	req := httptest.NewRequest(http.MethodPatch, "/products/1", bytes.NewBuffer(data))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rr := httptest.NewRecorder()

	PatchProductHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}

func TestDeleteProduct_Success(t *testing.T) {
	resetState()

	Products[1] = Product{ID: 1, Name: "Mouse", Price: 500}

	req := httptest.NewRequest(http.MethodDelete, "/products/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rr := httptest.NewRecorder()

	DeleteProductHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}

func TestDeleteProduct_NotFound(t *testing.T) {
	resetState()

	req := httptest.NewRequest(http.MethodDelete, "/products/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rr := httptest.NewRecorder()

	DeleteProductHandler(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}
