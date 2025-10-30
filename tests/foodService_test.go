package tests

import (
	"fmt"
	"log"
	"testing"

	"github.com/fmayo96/medvet-backend/internal/api"
	"github.com/fmayo96/medvet-backend/internal/config"
	"github.com/fmayo96/medvet-backend/internal/services"
)

func TestFoodSearch(t *testing.T) {
	cfg := config.LoadDebug()
	apiClient := api.NewFoodClient(cfg.UsdaBaseUrl, cfg.UsdaAPIKey)
	translateClient := api.NewTranslateClient(cfg.TranslateUrl, cfg.TranslateApiKey, cfg.TranslateApiHost)
	service := services.NewFoodService(apiClient, translateClient)
	foods, err := service.SearchFood("aceite de oliva")
	if err != nil {
		log.Fatalf("Error: %v", err.Error())
	}
	for _, food := range foods {
		fmt.Println(food.Description, ":", food.FdcID)
	}
}

func TestFoodById(t *testing.T) {
	cfg := config.LoadDebug()
	apiClient := api.NewFoodClient(cfg.UsdaBaseUrl, cfg.UsdaAPIKey)
	translateClient := api.NewTranslateClient(cfg.TranslateUrl, cfg.TranslateApiKey, cfg.TranslateApiHost)
	service := services.NewFoodService(apiClient, translateClient)
	food, err := service.FoodById(173111)
	if err != nil {
		log.Fatal(err.Error())
	}
	fmt.Println("Description: ", food.Description)
	fmt.Println("FdcId: ", food.FdcID)
	for k, v := range food.Nutrients {
		fmt.Println(k, ": ", v)
	}
}
