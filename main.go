package main

import (
	http2 "AvaAirportProject/api"
	"AvaAirportProject/database"
	"errors"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"log"
	"net/http"
	"os"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using system env")
	}

	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	database.InitDB(connString)
	database.CreateUsersTable()

	e := echo.New()

	http2.LoadRoutes(e)

	log.Println("Server starting on :8080")
	if err := e.Start(":8080"); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("Server failed to start: %v", err)
	}
}
