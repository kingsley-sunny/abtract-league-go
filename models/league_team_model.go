package models

import "abstract-league/models/base"

type LeagueTeam struct {
	base.Model
	LeagueID int     `gorm:"type:int;not null"`
	TeamID   int     `gorm:"type:int;not null"`
	League   *League `gorm:"foreignKey:LeagueID"`
	Team     *Team   `gorm:"foreignKey:TeamID"`
}
