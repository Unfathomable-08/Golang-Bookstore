package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/unfathomable-08/golang-bookstore/pkg/models"
	"github.com/unfathomable-08/golang-bookstore/pkg/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type BookController struct {
	DB *mongo.Collection
}

func BookControllers(db *mongo.Database) *BookController {
	return &BookController{
		DB: db.Collection("books"),
	}
}

func (bc *BookController) CreateBook(w http.ResponseWriter, r *http.Request) {
	var book models.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	book.ID = primitive.NewObjectID()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := bc.DB.InsertOne(ctx, book)
	if err != nil {
		utils.Error(w, http.StatusInternalServerError, "Failed to create book")
		return
	}

	utils.JSON(w, http.StatusCreated, book)
}

func (bc *BookController) GetBooks(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := bc.DB.Find(ctx, bson.M{})
	if err != nil {
		utils.Error(w, http.StatusInternalServerError, "Failed to fetch books")
		return
	}
	defer cursor.Close(ctx)

	var books []models.Book
	if err := cursor.All(ctx, &books); err != nil {
		utils.Error(w, http.StatusInternalServerError, "Failed to parse books")
		return
	}

	utils.JSON(w, http.StatusOK, books)
}

func (bc *BookController) GetBookByID(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid book ID")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var book models.Book
	if err := bc.DB.FindOne(ctx, bson.M{"_id": objID}).Decode(&book); err != nil {
		if err == mongo.ErrNoDocuments {
			utils.Error(w, http.StatusNotFound, "Book not found")
			return
		}
		utils.Error(w, http.StatusInternalServerError, "Failed to fetch book")
		return
	}

	utils.JSON(w, http.StatusOK, book)
}

func (bc *BookController) DeleteBook(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid book ID")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := bc.DB.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		utils.Error(w, http.StatusInternalServerError, "Failed to delete book")
		return
	}

	if res.DeletedCount == 0 {
		utils.Error(w, http.StatusNotFound, "Book not found")
		return
	}

	utils.JSON(w, http.StatusOK, map[string]string{"message": "Book deleted"})
}