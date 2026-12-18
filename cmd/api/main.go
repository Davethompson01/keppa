package main

import (
	"log"

	"github.com/joho/godotenv"
)

func main() {

	log.Printf("Application Started")
	env := godotenv.Load(".env")
	
	
}
