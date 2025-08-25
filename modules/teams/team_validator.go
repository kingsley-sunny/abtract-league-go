package teams

type TeamValidator struct {
	Name       string  `form:"name" json:"name" binding:"required"`
	Slug       string  `form:"slug" json:"slug"`
	Logo       string  `form:"logo" json:"logo"`
	Attack     float32 `form:"attack" json:"attack" binding:"required"`
	Defense    float32 `form:"defense" json:"defense" binding:"required"`
	Midfield   float32 `form:"midfield" json:"midfield" binding:"required"`
	Goalkeeper float32 `form:"goalkeeper" json:"goalkeeper"`
}
