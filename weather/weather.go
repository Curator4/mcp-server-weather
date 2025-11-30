package weather

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type WeatherClient struct {
	apikey      string
	baseURL     string // https://api.openweathermap.org/data/2.5
	measurement string // metric
}

type WeatherData struct {
	Weather []struct {
		ID          int    `json:"id"`
		Main        string `json:"main"`
		Description string `json:"description"`
		Icon        string `json:"icon"`
	} `json:"weather"`
	Main struct {
		Temp      float64 `json:"temp"`
		FeelsLike float64 `json:"feels_like"`
		TempMin   float64 `json:"temp_min"`
		TempMax   float64 `json:"temp_max"`
		Pressure  int     `json:"pressure"`
		Humidity  int     `json:"humidity"`
	} `json:"main"`
	Wind struct {
		Speed float64 `json:"speed"`
		Deg   int     `json:"deg"`
	} `json:"wind"`
	Name string `json:"name"`
}

func NewWeatherClient(apikey string) *WeatherClient {
	return &WeatherClient{
		apikey:      apikey,
		baseURL:     "https://api.openweathermap.org/data/2.5",
		measurement: "metric",
	}
}

func (w *WeatherClient) GetWeather(city, country string) (*WeatherData, error) {
	// https://api.openweathermap.org/data/2.5/weather?q={city name},{country code}&appid={API key}
	url := fmt.Sprintf("%s/weather?q=%s,%s&appid=%s&units=%s", w.baseURL, city, country, w.apikey, w.measurement)

	// http get
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch weather: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status: %d", resp.StatusCode)
	}

	var data WeatherData
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &data, nil
}
