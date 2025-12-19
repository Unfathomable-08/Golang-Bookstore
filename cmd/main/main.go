package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"github.com/unfathomable-08/golang-bookstore/pkg/lib"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system env")
	}

	db := lib.ConnectMongo()

	fmt.Println(db)
}