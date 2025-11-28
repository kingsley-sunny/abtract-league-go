package teams

import (
	"abstract-league/models"
	"fmt"
	"strings"
)

type TeamService interface {
	Create(team *TeamValidator) (models.Team, error)
	Update(id int, team *UpdateTeamValidator) (models.Team, error)
}

type teamService struct {
	teamRepository *TeamRepository
}

// constructor function
func NewTeamService() TeamService {
	return &teamService{
		teamRepository: NewTeamRepository(),
	}
}

func (s *teamService) Create(TeamValidator *TeamValidator) (models.Team, error) {
	// create the team
	slug := strings.ToLower(func() string {
		if TeamValidator.Slug != "" {
			return TeamValidator.Slug
		}
		return TeamValidator.Name
	}())
	slug = strings.ReplaceAll(slug, " ", "-")

	// check if the team already exists
	existingTeam := s.teamRepository.GetBySlug(slug)

	if existingTeam.ID != 0 {
		return models.Team{}, fmt.Errorf("team already exists")
	}

	existingTeam = s.teamRepository.GetTeamByName(TeamValidator.Name)

	if existingTeam.ID != 0 {
		return models.Team{}, fmt.Errorf("team Name already exists")
	}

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

func (s *teamService) Update(id int, TeamValidator *UpdateTeamValidator) (models.Team, error) {
	// update the team
	team, err := s.teamRepository.FindById(&models.Team{}, id)

	if err != nil {
		return models.Team{}, err
	}

	if team.ID == 0 {
		return models.Team{}, fmt.Errorf("team not found")
	}

	if TeamValidator.Name != "" {
		team.Name = TeamValidator.Name
	}

	if TeamValidator.Slug != "" {
		slug := strings.ReplaceAll(TeamValidator.Slug, " ", "-")
		team.Slug = slug
	}

	if TeamValidator.Logo != "" {
		team.Logo = &TeamValidator.Logo
	}

	if TeamValidator.Attack != 0 {
		team.Attack = TeamValidator.Attack
	}

	if TeamValidator.Defense != 0 {
		team.Defense = TeamValidator.Defense
	}

	if TeamValidator.Midfield != 0 {
		team.Midfield = TeamValidator.Midfield
	}

	if TeamValidator.Goalkeeper != 0 {
		team.Goalkeeper = &TeamValidator.Goalkeeper
	}

	// save the team
	updatedTeam, err := s.teamRepository.Update(&team)
	if err != nil {
		return models.Team{}, err
	}
	return updatedTeam, nil
}
