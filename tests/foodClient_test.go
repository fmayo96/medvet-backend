package tests

import (
	"testing"

	"github.com/fmayo96/medvet-backend/internal/api"
	"github.com/fmayo96/medvet-backend/internal/config"
)

func TestFoodByIdClient(t *testing.T) {
	cfg := config.LoadDebug()
	c := api.NewFoodClient(cfg.UsdaBaseUrl, cfg.UsdaAPIKey)
	c.FoodById(171413)
}
