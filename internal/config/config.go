package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	UsdaAPIKey       string
	UsdaBaseUrl      string
	TranslateApiKey  string
	TranslateApiHost string
	TranslateUrl     string
}

func Load() *Config {
	return &Config{
		UsdaAPIKey:       os.Getenv("USDA_API_KEY"),
		UsdaBaseUrl:      "https://api.nal.usda.gov/fdc/v1/",
		TranslateApiKey:  os.Getenv("X_RAPIDAPI_KEY"),
		TranslateApiHost: os.Getenv("X_RAPIDAPI_HOST"),
		TranslateUrl:     "https://google-translator9.p.rapidapi.com/v2",
	}
}

func LoadDebug() *Config {
	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatal(err.Error())
	}
	return &Config{
		UsdaAPIKey:       os.Getenv("USDA_API_KEY"),
		UsdaBaseUrl:      "https://api.nal.usda.gov/fdc/v1/",
		TranslateApiKey:  os.Getenv("X_RAPIDAPI_KEY"),
		TranslateApiHost: os.Getenv("X_RAPIDAPI_HOST"),
		TranslateUrl:     "https://google-translator9.p.rapidapi.com/v2",
	}
}
