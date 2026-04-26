package database

import (
	"fmt"

	"gorm-users-crud/internal/config"
	"gorm-users-crud/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func New(cfg config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("open gorm connection: %w", err)
	}

	if err = db.AutoMigrate(&model.User{}, &model.City{}, &model.UserCity{}, &model.WeatherHistory{}); err != nil {
		return nil, fmt.Errorf("auto migrate models: %w", err)
	}

	return db, nil
}
