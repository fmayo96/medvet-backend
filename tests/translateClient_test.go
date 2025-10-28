package tests

import (
	"testing"

	"github.com/fmayo96/medvet-backend/internal/api"
	"github.com/fmayo96/medvet-backend/internal/config"
)

func TestTranslate(t *testing.T) {
	cfg := config.LoadDebug()
	c := api.NewTranslateClient(cfg.TranslateUrl, cfg.TranslateApiKey, cfg.TranslateApiHost)
	c.Translate("Hola", "es", "en")
}
