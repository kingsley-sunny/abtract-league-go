package models

import "abstract-league/models/base"

type League struct {
	base.Model
	Name        string  `gorm:"type:varchar(255);not null"`
	Slug        *string `gorm:"type:varchar(255);"`
	Logo        *string `gorm:"type:varchar(255);"`
	Description *string `gorm:"type:text;"`
}
