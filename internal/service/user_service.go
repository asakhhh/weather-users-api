package service

import (
	"context"
	"errors"
	"strings"
	"sync"

	"gorm-users-crud/internal/client"
	"gorm-users-crud/internal/dto"
	"gorm-users-crud/internal/model"
	"gorm-users-crud/internal/repository"
)

var (
	ErrValidation       = errors.New("validation error")
	ErrEmailExists      = errors.New("email already exists")
	ErrUserNotFound     = repository.ErrUserNotFound
	ErrInvalidUserID    = errors.New("invalid user id")
	ErrCityNotFound     = repository.ErrCityNotFound
	ErrCityAlreadyAdded = repository.ErrCityAlreadyAdded
	ErrInvalidCityID    = errors.New("invalid city id")
)

type UserService interface {
	CreateUser(ctx context.Context, request dto.CreateUserRequest) (*dto.UserResponse, error)
	ListUsers(ctx context.Context) ([]dto.UserResponse, error)
	GetUserByID(ctx context.Context, id uint) (*dto.UserResponse, error)
	UpdateUser(ctx context.Context, id uint, request dto.UpdateUserRequest) (*dto.UserResponse, error)
	DeleteUser(ctx context.Context, id uint) error

	AddCity(ctx context.Context, id uint, request dto.AddCityRequest) error
	ListCities(ctx context.Context, id uint) ([]dto.CityResponse, error)
	DeleteCity(ctx context.Context, id uint, cityId uint) error
	GetUserWeather(ctx context.Context, id uint) ([]dto.UserCityWeatherResponse, error)
	GetUserWeatherHistory(ctx context.Context, id uint, city string, limit int, offset int) ([]dto.WeatherHistoryResponse, error)
}

type userService struct {
	repo          repository.UserRepository
	weatherClient client.WeatherProvider
}

type cityWeatherResult struct {
	city    model.City
	weather *client.CityWeather
	err     error
}

func NewUserService(repo repository.UserRepository, weatherClient client.WeatherProvider) UserService {
	return &userService{repo: repo, weatherClient: weatherClient}
}

func (s *userService) CreateUser(ctx context.Context, request dto.CreateUserRequest) (*dto.UserResponse, error) {
	request.Email = normalizeEmail(request.Email)
	if err := validateCreateRequest(request); err != nil {
		return nil, err
	}

	exists, err := s.repo.ExistsByEmail(ctx, request.Email, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrEmailExists
	}

	isActive := true
	if request.IsActive != nil {
		isActive = *request.IsActive
	}

	user := &model.User{
		Email:        request.Email,
		PasswordHash: request.PasswordHash,
		FirstName:    strings.TrimSpace(request.FirstName),
		LastName:     strings.TrimSpace(request.LastName),
		IsActive:     isActive,
	}

	if err = s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	response := toUserResponse(*user)
	return &response, nil
}

func (s *userService) ListUsers(ctx context.Context) ([]dto.UserResponse, error) {
	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]dto.UserResponse, 0, len(users))
	for _, user := range users {
		result = append(result, toUserResponse(user))
	}

	return result, nil
}

func (s *userService) GetUserByID(ctx context.Context, id uint) (*dto.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	response := toUserResponse(*user)
	return &response, nil
}

func (s *userService) UpdateUser(ctx context.Context, id uint, request dto.UpdateUserRequest) (*dto.UserResponse, error) {
	request.Email = normalizeEmail(request.Email)
	if err := validateUpdateRequest(request); err != nil {
		return nil, err
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	exists, err := s.repo.ExistsByEmail(ctx, request.Email, id)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrEmailExists
	}

	user.Email = request.Email
	user.PasswordHash = request.PasswordHash
	user.FirstName = strings.TrimSpace(request.FirstName)
	user.LastName = strings.TrimSpace(request.LastName)
	if request.IsActive != nil {
		user.IsActive = *request.IsActive
	}

	if err = s.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	response := toUserResponse(*user)
	return &response, nil
}

func (s *userService) DeleteUser(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *userService) AddCity(ctx context.Context, id uint, request dto.AddCityRequest) error {
	if request.CityID == 0 {
		return ErrInvalidCityID
	}
	return s.repo.AddCity(ctx, id, request.CityID)
}

func (s *userService) ListCities(ctx context.Context, id uint) ([]dto.CityResponse, error) {
	cities, err := s.repo.ListCities(ctx, id)
	if err != nil {
		return nil, err
	}

	result := make([]dto.CityResponse, 0, len(cities))
	for _, city := range cities {
		result = append(result, dto.CityResponse{ID: city.ID, Name: city.Name})
	}

	return result, nil
}

func (s *userService) DeleteCity(ctx context.Context, id uint, cityId uint) error {
	if cityId == 0 {
		return ErrInvalidCityID
	}
	return s.repo.DeleteCity(ctx, id, cityId)
}

func (s *userService) GetUserWeather(ctx context.Context, id uint) ([]dto.UserCityWeatherResponse, error) {
	cities, err := s.repo.ListCities(ctx, id)
	if err != nil {
		return nil, err
	}

	ch := make(chan cityWeatherResult, len(cities))
	var wg sync.WaitGroup
	for _, city := range cities {
		city := city
		wg.Add(1)
		go func() {
			defer wg.Done()
			weather, weatherErr := s.weatherClient.GetCityWeather(ctx, city.Name)
			ch <- cityWeatherResult{city: city, weather: weather, err: weatherErr}
		}()
	}
	wg.Wait()
	close(ch)

	result := make([]dto.UserCityWeatherResponse, 0, len(cities))
	history := make([]model.WeatherHistory, 0, len(cities))
	for item := range ch {
		if item.err != nil {
			return nil, item.err
		}
		result = append(result, dto.UserCityWeatherResponse{
			City:        item.city.Name,
			Temperature: item.weather.Temperature,
			Description: item.weather.Description,
		})
		history = append(history, model.WeatherHistory{
			UserID:      id,
			City:        item.city.Name,
			Temperature: item.weather.Temperature,
			Description: item.weather.Description,
		})
	}

	if err = s.repo.CreateWeatherHistory(ctx, history); err != nil {
		return nil, err
	}

	return result, nil
}

func (s *userService) GetUserWeatherHistory(ctx context.Context, id uint, city string, limit int, offset int) ([]dto.WeatherHistoryResponse, error) {
	history, err := s.repo.ListWeatherHistory(ctx, id, city, limit, offset)
	if err != nil {
		return nil, err
	}

	result := make([]dto.WeatherHistoryResponse, 0, len(history))
	for _, item := range history {
		result = append(result, dto.WeatherHistoryResponse{
			ID:          item.ID,
			UserID:      item.UserID,
			City:        item.City,
			Temperature: item.Temperature,
			Description: item.Description,
			RequestedAt: item.RequestedAt,
		})
	}

	return result, nil
}

func validateCreateRequest(request dto.CreateUserRequest) error {
	if request.Email == "" || request.PasswordHash == "" || strings.TrimSpace(request.FirstName) == "" || strings.TrimSpace(request.LastName) == "" {
		return ErrValidation
	}
	return nil
}

func validateUpdateRequest(request dto.UpdateUserRequest) error {
	if request.Email == "" || request.PasswordHash == "" || strings.TrimSpace(request.FirstName) == "" || strings.TrimSpace(request.LastName) == "" {
		return ErrValidation
	}
	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func toUserResponse(user model.User) dto.UserResponse {
	return dto.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Role:      user.Role,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
