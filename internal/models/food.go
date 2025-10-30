package models

type FoodIndex struct {
	Description string `json:"description"`
	FdcID       int    `json:"fdcId"`
}

type Food struct {
	Description string             `json:"description"`
	FdcID       int                `json:"fdcId"`
	Nutrients   map[string]float32 `json:"nutrients"`
}
