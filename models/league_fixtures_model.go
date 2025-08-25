package models

import (
	"abstract-league/models/base"
	"time"
)

type LeagueFixturesModel struct {
	base.Model
	LeagueID              int          `gorm:"type:int;not null"`
	SeasonID              int          `gorm:"type:int;not null"`
	HomeTeamID            int          `gorm:"type:int;not null"`
	AwayTeamID            int          `gorm:"type:int;not null"`
	HalfTimeHomeTeamGoals int          `gorm:"type:int;not null"`
	HalfTimeAwayTeamGoals int          `gorm:"type:int;not null"`
	HomeTeamGoals         int          `gorm:"type:int;not null"`
	AwayTeamGoals         int          `gorm:"type:int;not null"`
	MatchTime             time.Time    `gorm:"type:datetime;not null"`
	MatchWeek             int          `gorm:"type:int;not null"`
	Status                string       `gorm:"type:varchar(255);not null"`
	DateTime              time.Time    `gorm:"type:datetime;not null"`
	Date                  time.Time    `gorm:"type:datetime;not null"`
	League                *League      `gorm:"foreignKey:LeagueID"`
	Season                *SeasonModel `gorm:"foreignKey:SeasonID"`
	HomeTeam              *Team        `gorm:"foreignKey:HomeTeamID"`
	AwayTeam              *Team        `gorm:"foreignKey:AwayTeamID"`
}
