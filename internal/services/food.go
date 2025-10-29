package services

import (
	"log"

	"github.com/fmayo96/medvet-backend/internal/api"
	"github.com/fmayo96/medvet-backend/internal/models"
)

type FoodService struct {
	apiClient       *api.FoodClient
	translateClient *api.TranslateClient
}

func NewFoodService(apiClient *api.FoodClient, translateClient *api.TranslateClient) *FoodService {
	return &FoodService{apiClient: apiClient, translateClient: translateClient}
}

func (s *FoodService) SearchFood(search string) ([]models.FoodIndex, error) {
	translatedSearch, err := s.translateClient.Translate(search, "es", "en")
	if err != nil {
		return nil, err
	}
	foods, err := s.apiClient.SearchFood(translatedSearch)
	if err != nil {
		return nil, err
	}

	translatedFoods := []models.FoodIndex{}
	translatedFoodsChan := make(chan models.FoodIndex)
	for _, food := range foods {
		go func() {
			translation, err := s.translateClient.Translate(food.Description, "en", "es")
			if err != nil {
				log.Fatal(err.Error())
			}
			translatedFoodsChan <- models.FoodIndex{Description: translation, FdcID: food.FdcID}

		}()
	}
	for range len(foods) {
		tf := <-translatedFoodsChan
		translatedFoods = append(translatedFoods, tf)
	}
	return translatedFoods, nil
}

func (s *FoodService) FoodById(fdcId int) (*models.Food, error) {
	return s.apiClient.FoodById(fdcId)
	// Here I should Add the translations and the formatting of the : nutrients
}
