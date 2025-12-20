package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/unfathomable-08/golang-bookstore/pkg/controllers"
	"go.mongodb.org/mongo-driver/mongo"
)

func BookRoutes(router chi.Router, db *mongo.Database) {
	bookController := controllers.BookControllers(db)

	router.Route("/books", func(router chi.Router){
		router.Post("/", bookController.CreateBook)
		router.Get("/", bookController.GetBooks)
		router.Get("/{id}", bookController.GetBookByID)
		router.Delete("/{id}", bookController.DeleteBook)
	})
}