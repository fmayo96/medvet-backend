package services

import (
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
	return s.apiClient.SearchFood(translatedSearch)
}

func (s *FoodService) FoodById(fdcId int) (*models.Food, error) {
	return s.apiClient.FoodById(fdcId)
	// Here I should Add the translations and the formatting of the : nutrients
}
