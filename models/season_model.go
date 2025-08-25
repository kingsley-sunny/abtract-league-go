package models

import (
	"abstract-league/models/base"
	"time"
)

type SeasonModel struct {
	base.Model
	Name    string     `gorm:"type:varchar(255);not null"`
	Number  int        `gorm:"type:int;not null"`
	Year    *int       `gorm:"type:int;"`
	Slug    *string    `gorm:"type:varchar(255);"`
	StartAt *time.Time `gorm:"type:datetime;"`
	EndAt   *time.Time `gorm:"type:datetime;"`
}
