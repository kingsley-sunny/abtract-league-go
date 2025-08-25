package routes

import (
	"abstract-league/modules/teams"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Hello, World!"})
	})

	teamController := teams.NewTeamController()
	router.POST("/teams", teamController.CreateTeam)

	router.Run(":8080")
}
