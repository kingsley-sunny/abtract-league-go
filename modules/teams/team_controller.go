package teams

import (
	"abstract-league/base"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type TeamController struct {
	teamService TeamService
	base.BaseController
}

func NewTeamController() TeamController {
	return TeamController{
		teamService: NewTeamService(),
	}
}

var validate *validator.Validate = validator.New()

func (teamController *TeamController) CreateTeam(ginCtx *gin.Context) {
	var team TeamValidator
	if err := ginCtx.ShouldBindJSON(&team); err != nil {
		teamController.TransformErrorResponse(ginCtx, err, http.StatusBadRequest)
		return
	}

	var err = validate.Struct(&team)

	if err != nil {
		teamController.TransformErrorResponse(ginCtx, err, http.StatusBadRequest)
		return
	}

	createdTeam, err := teamController.teamService.Create(&team)
	if err != nil {
		teamController.TransformErrorResponse(ginCtx, err, http.StatusBadRequest)
		return
	}

	teamController.TransformResponse(ginCtx, createdTeam, http.StatusCreated)
}

func (teamController *TeamController) UpdateTeam(ginCtx *gin.Context) {
	var team UpdateTeamValidator
	if err := ginCtx.ShouldBindJSON(&team); err != nil {
		teamController.TransformErrorResponse(ginCtx, err, http.StatusBadRequest)
		return
	}

	var err = validate.Struct(&team)

	if err != nil {
		teamController.TransformErrorResponse(ginCtx, err, http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(ginCtx.Param("id"))
	if err != nil {
		teamController.TransformErrorResponse(ginCtx, err, http.StatusBadRequest)
		return
	}

	updatedTeam, err := teamController.teamService.Update(id, &team)
	if err != nil {
		teamController.TransformErrorResponse(ginCtx, err, http.StatusBadRequest)
		return
	}

	teamController.TransformResponse(ginCtx, updatedTeam, http.StatusOK)
}
