# Weather CLI

A simple Go command-line tool to fetch current weather information for any city using the [WeatherAPI](https://www.weatherapi.com/).

## Installation

```bash
git clone https://github.com/hornyak-laszlo/weather-cli-go.git
cd weather-cli-go
go build -o weather .
```

## Usage

First, set your WeatherAPI key:

```bash
export WEATHER_API_KEY="your_api_key_here"
```

Get the weather for a city:

```bash
./weather "London"
```

Output example:
```
The weather in London is: Partly cloudy with a temperature of 15.2 °C and feels like 14.1 °C.
```

## API Key

Get a free API key from [weatherapi.com](https://www.weatherapi.com/).

## Requirements

- Go 1.25+
- WeatherAPI key
