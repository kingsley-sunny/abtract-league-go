package models

import "abstract-league/models/base"

type Team struct {
	base.Model
	Name       string   `gorm:"type:varchar(255);not null"`
	Slug       string   `gorm:"type:varchar(255);unique;not null"`
	Logo       *string  `gorm:"type:varchar(255);"`
	Attack     float32  `gorm:"type:float;not null"`
	Defense    float32  `gorm:"type:float;not null"`
	Midfield   float32  `gorm:"type:float;not null"`
	Goalkeeper *float32 `gorm:"type:float;"`
	Total      float32  `gorm:"type:float;not null"`
}
