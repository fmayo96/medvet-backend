package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

type Body struct {
	Q      string `json:"q"`
	Source string `json:"source"`
	Target string `json:"target"`
	Format string `json:"format"`
}

type Response struct {
	Data struct {
		Translations []struct {
			TranslatedText string `json:"translatedText"`
		} `json:"translations"`
	} `json:"data"`
}

type TranslateClient struct {
	Url              string
	TranslateApiKey  string
	TranslateApiHost string
	client           *http.Client
}

func NewTranslateClient(url, apiKey, apiHost string) *TranslateClient {
	return &TranslateClient{
		Url:              url,
		TranslateApiKey:  apiKey,
		TranslateApiHost: apiHost,
		client:           &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *TranslateClient) Translate(text, src, dest string) (string, error) {
	data := Body{
		Q:      text,
		Source: src,
		Target: dest,
		Format: "text",
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		return "error", err
	}
	req, err := http.NewRequest("POST", c.Url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "error", err
	}
	req.Header.Set("x-rapidapi-key", c.TranslateApiKey)
	req.Header.Set("x-rapidapi-host", c.TranslateApiHost)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return "error", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "error", err
	}
	jsonResponse := &Response{}
	err = json.Unmarshal(body, jsonResponse)
	if err != nil {
		return "error", err
	}
	return jsonResponse.Data.Translations[0].TranslatedText, nil
}
