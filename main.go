package main

import (
	"SmsProvider-arvan/internal/server"
	"log"
	"os"

	"SmsProvider-arvan/internal/database"

	"github.com/joho/godotenv"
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

	e := server.New(db)
	log.Printf("API is running on port %s", port)
	log.Fatal(e.Start(":" + port))
}
