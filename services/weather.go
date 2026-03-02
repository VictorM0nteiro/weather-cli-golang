package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type CurrentWeather struct {
	Temperature float64 `json:"temperature_2m"`
	FeelsLike   float64 `json:"apparent_temperature"`
	Humidity    int     `json:"relative_humidity_2m"`
	WeatherCode int     `json:"weather_code"`
}

type DailyWeather struct {
	Date        []string  `json:"time"`
	MaxTemp     []float64 `json:"temperature_2m_max"`
	MinTemp     []float64 `json:"temperature_2m_min"`
	WeatherCode []int     `json:"weather_code"`
	Humidity    []float64 `json:"precipitation_probability_max"`
}

type WeatherResponse struct {
	Current CurrentWeather `json:"current"`
	Daily   DailyWeather   `json:"daily"`
}

func GetWeather(lat, lon float64, days int) (*WeatherResponse, error) {
	apiURL := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&current=temperature_2m,apparent_temperature,relative_humidity_2m,weather_code&daily=temperature_2m_max,temperature_2m_min,weather_code,precipitation_probability_max&forecast_days=%d&timezone=auto",
		lat, lon, days,
	)

	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("error calling weather API: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %v", err)
	}

	var result WeatherResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("error parsing JSON: %v", err)
	}

	return &result, nil
}

func GetWeatherDescription(code int) string {
	switch {
	case code == 0:
		return "☀️  Clear sky"
	case code <= 3:
		return "🌤️  Partly cloudy"
	case code <= 49:
		return "🌫️  Foggy"
	case code <= 59:
		return "🌦️  Drizzle"
	case code <= 69:
		return "🌧️  Rainy"
	case code <= 79:
		return "❄️  Snowy"
	case code <= 82:
		return "🌧️  Rain showers"
	case code <= 86:
		return "🌨️  Snow showers"
	case code <= 99:
		return "⛈️  Thunderstorm"
	default:
		return "🌡️  Unknown"
	}
}
