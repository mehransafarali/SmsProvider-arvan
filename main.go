package main

import (
	"log"
	"os"

	"SmsProvider-arvan/internal/database"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("could not load .env file")
	}

	db, err := database.Connect()
	if err != nil {
		log.Fatal("could not connect to MySQL: ", err)
	}
	defer db.Close()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	e := echo.New()

	log.Printf("API is running on port %s", port)
	log.Fatal(e.Start(":" + port))
}
