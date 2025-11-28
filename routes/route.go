package routes

import (
	"abstract-league/modules/teams"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {

	teamController := teams.NewTeamController()
	router.POST("/teams", teamController.CreateTeam)

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Hello, There, you shouldn't be here, but you are here. You are not welcome here."})
	})

	router.PATCH("/teams/:id", teamController.UpdateTeam)

}
