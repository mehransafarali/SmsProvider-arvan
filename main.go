package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("could not load .env file")
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	e := echo.New()

	log.Printf("API is running on port %s", port)
	log.Fatal(e.Start(":" + port))
}
