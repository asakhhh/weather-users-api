package model

type WeatherHistory struct {
	ID          uint    `gorm:"primaryKey" json:"id"`
	UserID      uint    `gorm:"not null;index:idx_weather_history_user_city" json:"user_id"`
	City        string  `gorm:"size:255;not null;index:idx_weather_history_user_city" json:"city"`
	Temperature float64 `gorm:"not null" json:"temperature"`
	Description string  `gorm:"size:255;not null" json:"description"`
	RequestedAt int64   `gorm:"not null;autoCreateTime:milli" json:"requested_at"`
}

func (WeatherHistory) TableName() string {
	return "weather_history"
}
