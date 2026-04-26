package model

type UserCity struct {
	UserID uint `gorm:"primaryKey"`
	CityID uint `gorm:"primaryKey"`

	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;"`
	City City `gorm:"foreignKey:CityID;constraint:OnDelete:CASCADE;"`
}

func (UserCity) TableName() string {
	return "users_cities"
}
