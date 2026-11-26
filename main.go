package main

import (
	"SmsProvider-arvan/delivery/server"
	"SmsProvider-arvan/repository/mysql"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("could not load .env file")
	}

	db, err := mysql.Connect()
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
