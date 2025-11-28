package teams

import (
	"abstract-league/models"
	"abstract-league/models/base"
)

type TeamRepository struct {
	base.BaseRepository[models.Team]
}

func NewTeamRepository() *TeamRepository {
	return &TeamRepository{
		BaseRepository: base.New[models.Team](),
	}
}

func (r *TeamRepository) GetBySlug(slug string) models.Team {
	var team models.Team
	team = r.BaseRepository.FindOne(&team, map[string]any{"slug": slug})
	return team
}

func (r *TeamRepository) GetTeamByName(name string) models.Team {
	var team models.Team
	team = r.BaseRepository.FindOne(&team, map[string]any{"name": name})
	return team
}
