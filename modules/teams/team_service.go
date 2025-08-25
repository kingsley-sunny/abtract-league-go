package teams

import (
	"abstract-league/models"
	"fmt"
	"strings"
)

type TeamService interface {
	Create(team *TeamValidator) (models.Team, error)
}

type teamService struct {
	teamRepository *TeamRepository
}

// constructor function
func NewTeamService() TeamService {
	return &teamService{
		// teamRepository: NewTeamRepository(),
	}
}

func (s *teamService) Create(TeamValidator *TeamValidator) (models.Team, error) {
	// create the team
	slug := strings.ToLower(TeamValidator.Name)
	slug = strings.ReplaceAll(slug, " ", "-")

	// calculate the total
	total := TeamValidator.Attack + TeamValidator.Defense + TeamValidator.Midfield

	team := models.Team{
		Name:     TeamValidator.Name,
		Slug:     slug,
		Attack:   TeamValidator.Attack,
		Defense:  TeamValidator.Defense,
		Midfield: TeamValidator.Midfield,
		Total:    total,
	}

	fmt.Println("team", team)

	// save the team
	fmt.Println("team", s.teamRepository)
	createdTeam, err := s.teamRepository.Create(&team)
	if err != nil {
		return models.Team{}, err
	}

	// return the team
	return createdTeam, nil
}
