package teams

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type TeamController struct {
	teamService TeamService
}

func NewTeamController() TeamController {
	return TeamController{
		teamService: NewTeamService(),
	}
}

func (c *TeamController) CreateTeam(ctx *gin.Context) {
	var team TeamValidator

	if err := ctx.ShouldBindJSON(&team); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	createdTeam, err := c.teamService.Create(&team)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, createdTeam)
}
