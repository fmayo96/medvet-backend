package main

import (
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/fmayo96/medvet-backend/internal/api"
	"github.com/fmayo96/medvet-backend/internal/config"
	"github.com/fmayo96/medvet-backend/internal/handlers"
	"github.com/fmayo96/medvet-backend/internal/services"
)

type App struct {
	foodHandler *handlers.FoodHandler
}

func (a *App) handler(request events.LambdaFunctionURLRequest) (events.LambdaFunctionURLResponse, error) {
	path := request.RequestContext.HTTP.Path

	switch {
	case path == "/api/search":
		return a.foodHandler.Search(request)
	case strings.HasPrefix(path, "/api/fdcId/"):
		// fdcId, err := strconv.Atoi(strings.TrimPrefix(path, "/api/fdcId/"))
		// if err != nil {
		// 	return  events.LambdaFunctionURLResponse{
		// 		StatusCode: http.StatusBadRequest,
		// 	}, err
		// }
		return a.foodHandler.FoodById(request)

	default:
		return events.LambdaFunctionURLResponse{
			StatusCode: 200,
			Body:       "Hello world",
		}, nil
	}

}

func main() {
	cfg := config.Load()
	apiClent := api.NewFoodClient(cfg.UsdaBaseUrl, cfg.UsdaAPIKey)
	translateClient := api.NewTranslateClient(cfg.TranslateUrl, cfg.TranslateApiKey, cfg.TranslateApiHost)
	foodServices := services.NewFoodService(apiClent, translateClient)
	foodHandler := handlers.NewFoodHandler(foodServices)
	app := &App{foodHandler: foodHandler}
	lambda.Start(app.handler)
}
