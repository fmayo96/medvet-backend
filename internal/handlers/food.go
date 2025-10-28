package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/fmayo96/medvet-backend/internal/services"
)

type FoodHandler struct {
	foodServices *services.FoodService
}

func NewFoodHandler(foodServices *services.FoodService) *FoodHandler {
	return &FoodHandler{foodServices: foodServices}
}

type SearchReq struct {
	Search string `json:"search"`
}

func (h *FoodHandler) Search(request events.LambdaFunctionURLRequest) (events.LambdaFunctionURLResponse, error) {
	body := &SearchReq{}
	if err := json.Unmarshal([]byte(request.Body), body); err != nil {
		return events.LambdaFunctionURLResponse{
			StatusCode: http.StatusBadRequest,
		}, err
	}
	foods, err := h.foodServices.SearchFood(body.Search)
	if err != nil {
		return events.LambdaFunctionURLResponse{
			StatusCode: http.StatusBadRequest,
		}, err
	}
	jsonFoods, err := json.Marshal(foods)
	if err != nil {
		return events.LambdaFunctionURLResponse{
			StatusCode: http.StatusInternalServerError,
		}, err
	}
	response := events.LambdaFunctionURLResponse{
		Body:       string(jsonFoods),
		StatusCode: http.StatusOK,
	}
	return response, nil
}

func (h *FoodHandler) FoodById(request events.LambdaFunctionURLRequest) (events.LambdaFunctionURLResponse, error) {
	path := request.RawPath
	pathSplit := strings.Split(path, "/")
	fdcId, err := strconv.Atoi(pathSplit[len(pathSplit)-1])
	if err != nil {
		return events.LambdaFunctionURLResponse{
			StatusCode: http.StatusBadRequest,
		}, err
	}
	food, err := h.foodServices.FoodById(fdcId)
	if err != nil {
		return events.LambdaFunctionURLResponse{
			StatusCode: http.StatusNotFound,
		}, err
	}
	jsonFood, err := json.Marshal(food)
	if err != nil {
		return events.LambdaFunctionURLResponse{
			StatusCode: http.StatusInternalServerError,
		}, err
	}
	return events.LambdaFunctionURLResponse{
		StatusCode: http.StatusOK,
		Body:       string(jsonFood),
	}, nil
}
