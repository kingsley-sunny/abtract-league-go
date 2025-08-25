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
