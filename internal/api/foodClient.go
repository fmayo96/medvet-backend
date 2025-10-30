package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/fmayo96/medvet-backend/internal/models"
)

type RespSearch struct {
	Foods []models.FoodIndex `json:"foods"`
}

type ReqBody struct {
	Query    string   `json:"query"`
	DataType []string `json:"dataType"`
	PageSize int      `json:"pageSize"`
}

type RespFoodById struct {
	Description   string `json:"description"`
	FdcID         int    `json:"fdcId"`
	FoodNutrients []struct {
		Nutrient struct {
			Name     string `json:"name"`
			UnitName string `json:"unitName"`
		}
		Amount float32 `json:"amount"`
	} `json:"foodNutrients"`
}

type FoodClient struct {
	usdaApiKey  string
	usdaBaseUrl string
	client      *http.Client
}

func NewFoodClient(usdaBaseUrl, usdaApiKey string) *FoodClient {
	return &FoodClient{
		usdaApiKey:  usdaApiKey,
		usdaBaseUrl: usdaBaseUrl,
		client:      &http.Client{},
	}
}

func (c *FoodClient) SearchFood(search string) ([]models.FoodIndex, error) {
	url := fmt.Sprintf("%s/foods/search?api_key=%s", c.usdaBaseUrl, c.usdaApiKey)
	data := ReqBody{
		Query:    search,
		DataType: []string{"SR Legacy"},
		PageSize: 10,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	foods := &RespSearch{}
	if err := json.Unmarshal(body, foods); err != nil {
		return nil, err
	}
	return foods.Foods, nil
}

func (c *FoodClient) FoodById(fdcId int) (*models.Food, error) {
	url := fmt.Sprintf("%s/food/%d?api_key=%s", c.usdaBaseUrl, fdcId, c.usdaApiKey)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	jsonBody := &RespFoodById{}
	err = json.Unmarshal(body, jsonBody)
	if err != nil {
		return nil, err
	}
	food := &models.Food{
		Description: jsonBody.Description,
		FdcID:       jsonBody.FdcID,
		Nutrients:   make(map[string]float32),
	}
	for _, nutrient := range jsonBody.FoodNutrients[1:] {
		if nutrient.Nutrient.UnitName == "kJ" {
			continue
		}
		if strings.Contains(nutrient.Nutrient.Name, ":") {
			splitName := strings.Split(nutrient.Nutrient.Name, " ")
			name := strings.Join(splitName[1:], " ")
			food.Nutrients[name] = nutrient.Amount
			continue
		}
		food.Nutrients[nutrient.Nutrient.Name] = nutrient.Amount
	}
	return food, nil
}
