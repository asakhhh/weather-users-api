package model

type City struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"size:255;not null;unique" json:"email"`
}

func (City) TableName() string {
	return "cities"
}
