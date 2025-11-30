package main

import (
	"context"
	"log"
	"os"

	"github.com/curator4/mcp-server-weather/weather"

	"github.com/joho/godotenv"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type GetCurrentWeatherInput struct {
	City    string `json:"city" jsonschema:"City name (required)"`
	Country string `json:"country" jsonschema:"Country code (required) - use ISO 3166-1 alpha-2 format (e.g. 'US', 'UK', 'FR')"`
}

type GetCurrentWeatherOutput struct {
	Data *weather.WeatherData `json:"data" jsonschema:"Current weather data for the requested location"`
}

var weatherClient *weather.WeatherClient

func main() {
	// Try loading .env, but don't fail if it doesn't exist (env var might be set directly)
	godotenv.Load()

	apikey := os.Getenv("OPENWEATHER_APIKEY")
	if apikey == "" {
		log.Fatal("apikey not set")
	}

	weatherClient = weather.NewWeatherClient(apikey)
	server := mcp.NewServer(&mcp.Implementation{Name: "weather", Version: "V1.0.0"}, nil)
	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "getCurrentWeather",
			Description: "Fetches current weather for a specific city and country. Both city name and country code are required.",
		},
		handleGetCurrentWeather)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

func handleGetCurrentWeather(ctx context.Context, req *mcp.CallToolRequest, input GetCurrentWeatherInput) (*mcp.CallToolResult, GetCurrentWeatherOutput, error) {
	return getCurrentWeather(ctx, req, input, weatherClient)
}

func getCurrentWeather(ctx context.Context, req *mcp.CallToolRequest, input GetCurrentWeatherInput, client *weather.WeatherClient) (
	*mcp.CallToolResult,
	GetCurrentWeatherOutput,
	error,
) {
	weatherData, err := client.GetWeather(input.City, input.Country)
	if err != nil {
		log.Printf("failed to get weather data: %v", err)
		return nil, GetCurrentWeatherOutput{}, err
	}

	return nil, GetCurrentWeatherOutput{Data: weatherData}, nil
}
