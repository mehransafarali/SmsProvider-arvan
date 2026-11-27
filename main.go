package main

import (
	"SmsProvider-arvan/delivery/server"
	"SmsProvider-arvan/repository/mysql"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("could not load .env file")
	}

	expressSLADuration, err := time.ParseDuration(os.Getenv("EXPRESS_SLA"))
	if err != nil {
		log.Fatal("invalid EXPRESS_SLA value: ", err)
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

	e := server.New(db, expressSLADuration)

	log.Printf("API is running on port %s", port)
	log.Fatal(e.Start(":" + port))
}
