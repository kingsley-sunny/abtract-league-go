package teams

type TeamValidator struct {
	Name       string  `form:"name" json:"name" binding:"required" validate:"required,min=3,max=255"`
	Slug       string  `form:"slug" json:"slug" validate:"omitempty,min=3,max=255"`
	Logo       string  `form:"logo" json:"logo"`
	Attack     float32 `form:"attack" json:"attack" binding:"required" validate:"required,min=0,max=100"`
	Defense    float32 `form:"defense" json:"defense" binding:"required" validate:"required,min=0,max=100"`
	Midfield   float32 `form:"midfield" json:"midfield" binding:"required" validate:"required,min=0,max=100"`
	Goalkeeper float32 `form:"goalkeeper" json:"goalkeeper"`
}

type UpdateTeamValidator struct {
	Name       string  `form:"name" json:"name" binding:"omitempty" validate:"omitempty,min=3,max=255"`
	Slug       string  `form:"slug" json:"slug" validate:"omitempty,min=3,max=255"`
	Logo       string  `form:"logo" json:"logo"`
	Attack     float32 `form:"attack" json:"attack" binding:"omitempty" validate:"omitempty,min=0,max=100"`
	Defense    float32 `form:"defense" json:"defense" binding:"omitempty" validate:"omitempty,min=0,max=100"`
	Midfield   float32 `form:"midfield" json:"midfield" binding:"omitempty" validate:"omitempty,min=0,max=100"`
	Goalkeeper float32 `form:"goalkeeper" json:"goalkeeper"`
}
