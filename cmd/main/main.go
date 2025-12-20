package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	"github.com/unfathomable-08/golang-bookstore/pkg/lib"
	"github.com/unfathomable-08/golang-bookstore/pkg/routes"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system env")
	}

	db := lib.ConnectMongo()

	router := chi.NewRouter()

	routes.BookRoutes(router, db)

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", router)
}