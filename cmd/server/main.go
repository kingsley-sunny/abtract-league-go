package main

import (
	"abstract-league/config"
	"abstract-league/database"
	dbMigrator "abstract-league/database/migrations"
	"abstract-league/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadEnv()

	setupDatabase()
	setupRoutes()
}

func setupDatabase() {
	database.ConnectDB()
	dbMigrator.Migrate()
}

func setupRoutes() {
	router := gin.Default()
	routes.SetupRoutes(router)
	router.Run(":8080")
}
