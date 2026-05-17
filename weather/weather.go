package weather

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

const weatherBaseURL = "https://weather.visualcrossing.com/VisualCrossingWebServices/rest/services/timeline/"

type WeatherResponse struct {
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
	ResolvedAddress string  `json:"resolvedAddress"`
	Address         string  `json:"address"`
	Timezone        string  `json:"timezone"`
	TzOffset        float64 `json:"tzoffset"`
}

func FetchVisualCrossingWeather(URL string) (*WeatherResponse, error) {
	if URL == "" {
		return nil, fmt.Errorf("Missing URL")
	}

	res, err := http.Get(URL)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("Weather API returned status %w", err)
	}
	var weather WeatherResponse

	err = json.NewDecoder(res.Body).Decode(&weather)
	if err != nil {
		return nil, fmt.Errorf("Unable to decode weather response %w", err)
	}

	return &weather, nil
}

func buildURL(location string, apiKey string) string {
	params := url.Values{}
	params.Set("key", apiKey)
	params.Set("contentType", "json")
	params.Set("unitGroup", "metric")
	return weatherBaseURL + location + "?" + params.Encode()
}

func WeatherHandler(apiKey string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		location := r.URL.Query().Get("location")
		if location == "" {
			http.Error(w, "No location query parameter provided", http.StatusBadRequest)
			return
		}

		URL := buildURL(location, apiKey)
		weather, err := FetchVisualCrossingWeather(URL)
		if err != nil {
			http.Error(w, "Unable to fetch from Weather API", http.StatusBadGateway)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(weather); err != nil {
			http.Error(w, "Unable to encode json response", http.StatusInternalServerError)
		}

	}
}
