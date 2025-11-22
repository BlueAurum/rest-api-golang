package main

import (
	"lesson/database"
	"lesson/handlers"
	"lesson/middleware"
	"lesson/models"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {

	database.Connect()

	productRepo := models.NewProductRepository(database.DB)
	productHandler := handlers.NewProductHandler(productRepo)

	var router = mux.NewRouter()

	router.Use(middleware.LoggingMiddleware)
	router.Use(middleware.CORSMiddleware)
	router.Use(middleware.SecurityMiddleware)

	var api = router.PathPrefix("/api/v1").Subrouter()

	api.HandleFunc("/products", productHandler.GetProducts).Methods("GET")
	api.HandleFunc("/product/{id}", productHandler.GetProductById).Methods("GET")
	api.HandleFunc("/products", productHandler.CreateProduct).Methods("POST")
	api.HandleFunc("/product/{id}", productHandler.UpdateProduct).Methods("PUT")
	api.HandleFunc("/product/{id}", productHandler.DeleteProduct).Methods("DELETE")

	log.Fatal(http.ListenAndServe(":8080", router))

}
