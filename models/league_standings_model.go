package models

import "abstract-league/models/base"

type LeagueStandingsModel struct {
	base.Model
	LeagueID       int          `gorm:"type:int;not null"`
	SeasonID       int          `gorm:"type:int;not null"`
	TeamID         int          `gorm:"type:int;not null"`
	Played         int          `gorm:"type:int;not null"`
	Won            int          `gorm:"type:int;not null"`
	Draw           int          `gorm:"type:int;not null"`
	Lost           int          `gorm:"type:int;not null"`
	GoalsFor       int          `gorm:"type:int;not null"`
	GoalsAgainst   int          `gorm:"type:int;not null"`
	GoalDifference int          `gorm:"type:int;not null"`
	Points         int          `gorm:"type:int;not null"`
	League         *League      `gorm:"foreignKey:LeagueID"`
	Season         *SeasonModel `gorm:"foreignKey:SeasonID"`
	Team           *Team        `gorm:"foreignKey:TeamID"`
}
