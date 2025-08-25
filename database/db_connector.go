package database

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	connectionLink := getConnectionString()
	log.Println("Connection string: ", connectionLink)
	db, err := gorm.Open(mysql.Open(connectionLink), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database: " + err.Error())
	}
	DB = db
}

func getConnectionString() string {
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	database := os.Getenv("DB_NAME")

	// Log all environment variables for debugging
	log.Println("DB_USER: ", user)
	log.Println("DB_PASSWORD: ", "[REDACTED]")
	log.Println("DB_HOST: ", host)
	log.Println("DB_PORT: ", port)
	log.Println("DB_NAME: ", database)

	// Check for missing environment variables
	if user == "" || password == "" || host == "" || port == "" || database == "" {
		log.Println("Warning: One or more database environment variables are empty!")
		log.Println("Please ensure the following are set: DB_USER, DB_PASSWORD, DB_HOST, DB_PORT, DB_NAME")
	}

	connectionString := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, password, host, port, database)

	return connectionString
}

func GetDB() *gorm.DB {
	return DB
}
