package config

import (
	"log"

	"github.com/joho/godotenv"
)

func LoadEnv() {

	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Warning: Could not load .env file, using system environment variables")
	}
}
