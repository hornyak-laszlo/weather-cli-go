package weatherapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

var apiKey = os.Getenv("WEATHER_API_KEY")
var apiUrl = "http://api.weatherapi.com/v1/current.json"

type WeatherResponse struct {
	Location struct {
		Name    string `json:"name"`
		Country string `json:"country"`
	} `json:"location"`
	Current struct {
		TempC     float64 `json:"temp_c"`
		Condition struct {
			Text string `json:"text"`
		} `json:"condition"`
		FeelslikeC float64 `json:"feelslike_c"`
	} `json:"current"`
}

func GetWeather(city string) (WeatherResponse, error) {
	res, err := http.Get(apiUrl + "?key=" + apiKey + "&q=" + city)

	if err != nil {
		return WeatherResponse{}, err
	}

	defer res.Body.Close()
	var weatherResponse WeatherResponse
	if err := json.NewDecoder(res.Body).Decode(&weatherResponse); err != nil {
		return WeatherResponse{}, err
	}

	if res.StatusCode != http.StatusOK {
		return WeatherResponse{}, fmt.Errorf("Error fetching weather data: %s", res.Status)
	}
	return weatherResponse, nil
}
