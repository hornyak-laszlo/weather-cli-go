package main

import (
	"fmt"
	"os"

	weather_api "github.com/hornyak-laszlo/weather-cli-go/weather-api"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Please provide a city name as an argument.")
		return
	}

	city := os.Args[1]
	if city == "" {
		fmt.Println("Please provide a city name as an argument.")
		return
	}

	weather, err := weather_api.GetWeather(city)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("The weather in", city, "is:", weather.Current.Condition.Text, "with a temperature of", weather.Current.TempC, "°C and feels like", weather.Current.FeelslikeC, "°C.")
}
