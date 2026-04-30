package repository

import (
	"context"
	"errors"

	"gorm-users-crud/internal/model"

	"gorm.io/gorm"
)

var ErrUserNotFound = errors.New("user not found")
var ErrCityNotFound = errors.New("city not found")
var ErrCityAlreadyAdded = errors.New("city already added")

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	List(ctx context.Context) ([]model.User, error)
	GetByID(ctx context.Context, id uint) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
	Delete(ctx context.Context, id uint) error
	ExistsByEmail(ctx context.Context, email string, excludeID uint) (bool, error)

	ExistsCityById(ctx context.Context, id uint) (bool, error)
	AddCity(ctx context.Context, id uint, cityId uint) error
	ListCities(ctx context.Context, id uint) ([]model.City, error)
	DeleteCity(ctx context.Context, id uint, cityId uint) error
	CreateWeatherHistory(ctx context.Context, history []model.WeatherHistory) error
	ListWeatherHistory(ctx context.Context, userID uint, city string, limit int, offset int) ([]model.WeatherHistory, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *userRepository) List(ctx context.Context) ([]model.User, error) {
	var users []model.User
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

func (r *userRepository) GetByID(ctx context.Context, id uint) (*model.User, error) {
	var user model.User
	if err := r.db.WithContext(ctx).First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	if err := r.db.WithContext(ctx).Where("LOWER(email) = LOWER(?)", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Update(ctx context.Context, user *model.User) error {
	result := r.db.WithContext(ctx).Save(user)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (r *userRepository) Delete(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&model.User{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (r *userRepository) ExistsByEmail(ctx context.Context, email string, excludeID uint) (bool, error) {
	query := r.db.WithContext(ctx).Model(&model.User{}).Where("LOWER(email) = LOWER(?)", email)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *userRepository) ExistsCityById(ctx context.Context, id uint) (bool, error) {
	var count int64
	if err := r.db.
		WithContext(ctx).
		Model(&model.City{}).
		Where("id = ?", id).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *userRepository) AddCity(ctx context.Context, id uint, cityId uint) error {
	var userCount int64
	if err := r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Count(&userCount).Error; err != nil {
		return err
	}
	if userCount == 0 {
		return ErrUserNotFound
	}

	var cityCount int64
	if err := r.db.WithContext(ctx).Model(&model.City{}).Where("id = ?", cityId).Count(&cityCount).Error; err != nil {
		return err
	}
	if cityCount == 0 {
		return ErrCityNotFound
	}

	var linkCount int64
	if err := r.db.WithContext(ctx).
		Model(&model.UserCity{}).
		Where("user_id = ? AND city_id = ?", id, cityId).
		Count(&linkCount).Error; err != nil {
		return err
	}
	if linkCount > 0 {
		return ErrCityAlreadyAdded
	}

	return r.db.WithContext(ctx).Create(&model.UserCity{UserID: id, CityID: cityId}).Error
}

func (r *userRepository) ListCities(ctx context.Context, id uint) ([]model.City, error) {
	var userCount int64
	if err := r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Count(&userCount).Error; err != nil {
		return nil, err
	}
	if userCount == 0 {
		return nil, ErrUserNotFound
	}

	var cities []model.City
	if err := r.db.WithContext(ctx).
		Table(model.City{}.TableName()).
		Select("cities.*").
		Joins("JOIN users_cities uc ON uc.city_id = cities.id").
		Where("uc.user_id = ?", id).
		Order("cities.id ASC").
		Scan(&cities).Error; err != nil {
		return nil, err
	}

	return cities, nil
}

func (r *userRepository) DeleteCity(ctx context.Context, id uint, cityId uint) error {
	var userCount int64
	if err := r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Count(&userCount).Error; err != nil {
		return err
	}
	if userCount == 0 {
		return ErrUserNotFound
	}

	result := r.db.WithContext(ctx).Where("user_id = ? AND city_id = ?", id, cityId).Delete(&model.UserCity{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrCityNotFound
	}

	return nil
}

func (r *userRepository) CreateWeatherHistory(ctx context.Context, history []model.WeatherHistory) error {
	if len(history) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&history).Error
}

func (r *userRepository) ListWeatherHistory(ctx context.Context, userID uint, city string, limit int, offset int) ([]model.WeatherHistory, error) {
	var userCount int64
	if err := r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", userID).Count(&userCount).Error; err != nil {
		return nil, err
	}
	if userCount == 0 {
		return nil, ErrUserNotFound
	}

	query := r.db.WithContext(ctx).Model(&model.WeatherHistory{}).Where("user_id = ?", userID)
	if city != "" {
		query = query.Where("LOWER(city) = LOWER(?)", city)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}
	if limit > 0 {
		query = query.Limit(limit)
	}

	var history []model.WeatherHistory
	if err := query.Order("requested_at DESC").Find(&history).Error; err != nil {
		return nil, err
	}

	return history, nil
}
