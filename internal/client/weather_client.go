package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type WeatherProvider interface {
	GetCityWeather(ctx context.Context, city string) (*CityWeather, error)
}

type WeatherClient struct {
	httpClient      *http.Client
	baseURLForecast string
	baseURLGeocode  string
}

type CityWeather struct {
	Temperature float64
	Description string
}

type openMeteoWeatherResponse struct {
	CurrentWeather struct {
		Temperature float64 `json:"temperature"`
		Weathercode int     `json:"weathercode"`
	} `json:"current_weather"`
}

type openMeteoGeocodeResponse struct {
	Results []struct {
		Name      string  `json:"name"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"results"`
}

func NewWeatherClient(httpClient *http.Client) *WeatherClient {
	return &WeatherClient{
		httpClient:      httpClient,
		baseURLForecast: "https://api.open-meteo.com/v1/forecast",
		baseURLGeocode:  "https://geocoding-api.open-meteo.com/v1/search",
	}
}

func (c *WeatherClient) GetCityWeather(ctx context.Context, city string) (*CityWeather, error) {
	lat, lon, err := c.getCityCoordinates(ctx, city)
	if err != nil {
		return nil, err
	}

	u, err := url.Parse(c.baseURLForecast)
	if err != nil {
		return nil, fmt.Errorf("parse base forecast url: %w", err)
	}

	q := u.Query()
	q.Set("latitude", fmt.Sprintf("%.4f", lat))
	q.Set("longitude", fmt.Sprintf("%.4f", lon))
	q.Set("current_weather", "true")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create forecast request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call external forecast api: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("external forecast api returned status: %d", resp.StatusCode)
	}

	var result openMeteoWeatherResponse
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode external forecast api response: %w", err)
	}

	return &CityWeather{
		Temperature: result.CurrentWeather.Temperature,
		Description: mapWeatherCode(result.CurrentWeather.Weathercode),
	}, nil
}

func (c *WeatherClient) getCityCoordinates(ctx context.Context, city string) (float64, float64, error) {
	u, err := url.Parse(c.baseURLGeocode)
	if err != nil {
		return 0, 0, fmt.Errorf("parse base geocode url: %w", err)
	}

	q := u.Query()
	q.Set("name", city)
	q.Set("count", "10")
	q.Set("language", "en")
	q.Set("format", "json")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, 0, fmt.Errorf("create geocode request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, 0, fmt.Errorf("call external geocode api: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, 0, fmt.Errorf("external geocode api returned status: %d", resp.StatusCode)
	}

	var result openMeteoGeocodeResponse
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, 0, fmt.Errorf("decode external geocode api response: %w", err)
	}
	if len(result.Results) == 0 {
		return 0, 0, fmt.Errorf("city not found")
	}

	for _, item := range result.Results {
		if strings.EqualFold(item.Name, city) {
			return item.Latitude, item.Longitude, nil
		}
	}

	return result.Results[0].Latitude, result.Results[0].Longitude, nil
}

func mapWeatherCode(code int) string {
	switch code {
	case 0:
		return "clear"
	case 1, 2, 3:
		return "partly cloudy"
	case 45, 48:
		return "fog"
	case 51, 53, 55:
		return "drizzle"
	case 61, 63, 65:
		return "rain"
	case 71, 73, 75:
		return "snow"
	case 95:
		return "thunderstorm"
	default:
		return "unknown"
	}
}
