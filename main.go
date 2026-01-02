package main

import (
	"ekart/auth"
	"ekart/producthandler"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {

	r := mux.NewRouter()
	r.HandleFunc("/api/register", auth.RegisterHandler).Methods("POST")
	r.HandleFunc("/api/login", auth.LoginHandler).Methods("POST")

	r.Handle("/api/product", auth.AuthMiddleware(http.HandlerFunc(producthandler.CreateProductHandler))).Methods("POST")
	r.Handle("/api/product", auth.AuthMiddleware(http.HandlerFunc(producthandler.ReadAllProductsHandler))).Methods("GET")
	r.Handle("/api/product/{id}", auth.AuthMiddleware(http.HandlerFunc(producthandler.ReadProductHandler))).Methods("GET")
	r.Handle("/api/product/{id}", auth.AuthMiddleware(http.HandlerFunc(producthandler.PatchProductHandler))).Methods("PATCH")
	r.Handle("/api/product/{id}", auth.AuthMiddleware(http.HandlerFunc(producthandler.DeleteProductHandler))).Methods("DELETE")
	r.Handle("/api/product/{id}", auth.AuthMiddleware(http.HandlerFunc(producthandler.UpdateProductHandler))).Methods("PUT")

	http.ListenAndServe(":8082", r)
}
