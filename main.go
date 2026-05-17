package main

import (
	"log"
	"net/http"
	"os"

	"github.com/KevinTran1079/reverseproxy/proxy"
	"github.com/KevinTran1079/reverseproxy/weather"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	WEATHER_API_KEY := os.Getenv("WEATHER_API_KEY")

	weatherMux := http.NewServeMux()
	weatherMux.HandleFunc("/weather", weather.WeatherHandler(WEATHER_API_KEY))
	weatherMux.HandleFunc("/weather/", weather.WeatherHandler(WEATHER_API_KEY))

	go func() {
		log.Println("Weather server listening on :8002")
		log.Fatal(http.ListenAndServe(":8002", weatherMux))
	}()

	weatherProxy, err := proxy.NewReverseProxy("http://localhost:8002")
	if err != nil {
		log.Fatal(err)
	}

	proxyMux := http.NewServeMux()
	proxyMux.Handle("/weather", weatherProxy)
	proxyMux.Handle("/weather/", weatherProxy)

	log.Println("Proxy server listening on :8001")
	log.Fatal(http.ListenAndServe(":8001", proxyMux))
}
