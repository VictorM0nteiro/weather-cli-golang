package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type Location struct {
	Name      string  `json:"name"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type GeocodingResponse struct {
	Results []Location `json:"results"`
}

func GetCoordinates(city string) (*Location, error) {
	encodedCity := url.QueryEscape(city)
	apiURL := fmt.Sprintf("https://geocoding-api.open-meteo.com/v1/search?name=%s&count=1&language=en&format=json", encodedCity)

	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("error calling geocoding API: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading geocoding API response: %v", err)
	}

	var result GeocodingResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("error parsing geocoding API response: %v", err)
	}

	if len(result.Results) == 0 {
		return nil, fmt.Errorf("City '%s' not found", city)
	}

	return &result.Results[0], nil
}
