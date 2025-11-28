package main

import (
	"abstract-league/config"
	"abstract-league/database"
	dbMigrator "abstract-league/database/migrations"
	"abstract-league/middlewares"
	"abstract-league/routes"
	"net/http"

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

	setupMiddlewares(router)

	routes.SetupRoutes(router)

	http.ListenAndServe(":8080", router)
}

func setupMiddlewares(router *gin.Engine) {
	router.Use(middlewares.ErrorHandlerMiddleware())
}
