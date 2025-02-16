package main

import (
	"grocery/database"
	"log"
)

func main() {
	err := database.Connect()
	if err != nil {
		log.Println("Error while connecting to database")
		return 
	}
}