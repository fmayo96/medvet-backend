package services

import (
	"encoding/json"
	"log"
	"strings"

	"github.com/fmayo96/medvet-backend/internal/api"
	"github.com/fmayo96/medvet-backend/internal/models"
)

type Dictionary map[string]string

var body []byte = []byte(`
{
  "Item Name": "Nombre",
  "USDA ID": "Identificaci\u00f3n del USDA",
  "Type": "Tipo",
  "Serving Size": "Tama\u00f1o Porci\u00f3n",
  "Water": "Agua",
  "Energy": "Energ\u00eda",
  "Protein": "Prote\u00edna",
  "Total lipid (fat)": "L\u00edpidos totales (grasas)",
  "Ash": "Ceniza",
  "Carbohydrate, by difference": "Carbohidratos, por diferencia",
  "Fiber, total dietary": "Fibra, total",
  "Minerals": "Minerales",
  "Calcium, Ca": "Calcio, Ca",
  "Iron, Fe": "Hierro, Fe",
  "Magnesium, Mg": "Magnesio, Mg",
  "Phosphorus, P": "F\u00f3sforo, P",
  "Potassium, K": "Potasio, K",
  "Sodium, Na": "Sodio, Na",
  "Zinc, Zn": "Zinc, Zn",
  "Copper, Cu": "Cobre, Cu",
  "Manganese, Mn": "Manganeso, Mn",
  "Selenium, Se": "Selenio, Se",
  "Chloride, Cl": "Cloruro, Cl",
  "Iodine, I": "Yodo, I",
  "Vitamins": "Vitaminas",
  "Vitamin C, total ascorbic acid": "Vitamina C",
  "Thiamin": "Tiamina",
  "Riboflavin": "Riboflavina",
  "Niacin": "Niacina",
  "Pantothenic acid": "\u00c1cido pantot\u00e9nico",
  "Vitamin B-6": "Vitamina B-6",
  "Folate, total": "Folato, total",
  "Choline, total": "Colina, total",
  "Betaine": "Beta\u00edna",
  "Vitamin B-12": "Vitamina B-12",
  "Retinol": "Retinol",
  "Carotene, beta": "Caroteno, beta",
  "Carotene, alpha": "Caroteno, alfa",
  "Cryptoxanthin, beta": "Criptoxantina, beta",
  "Lycopene": "Licopeno",
  "Lutein + zeaxanthin": "Lute\u00edna + zeaxantina",
  "Vitamin E (alpha-tocopherol)": "Vitamina E (alfa-tocoferol)",
  "Tocopherol, beta": "Tocoferol, beta",
  "Tocopherol, gamma": "Tocoferol, gamma",
  "Tocopherol, delta": "Tocoferol, delta",
  "Tocotrienol, alpha": "Tocotrienol, alfa",
  "Tocotrienol, beta": "Tocotrienol, beta",
  "Tocotrienol, gamma": "Tocotrienol, gamma",
  "Tocotrienol, delta": "Tocotrienol, delta",
  "Vitamin D3 (cholecalciferol)": "Vitamina D3 (colecalciferol)",
  "Vitamin K (phylloquinone)": "Vitamina K (filoquinona)",
  "Fats": "Grasas",
  "Fatty acids, total saturated": "\u00c1cidos grasos, saturados totales",
  "4:0": "4:0",
  "6:0": "6:0",
  "8:0": "8:0",
  "10:0": "10:0",
  "12:0": "12:0",
  "14:0": "14:0",
  "15:0": "15:0",
  "16:0": "16:0",
  "17:0": "17:0",
  "18:0": "18:0",
  "20:0": "20:0",
  "22:0": "22:0",
  "24:0": "24:0",
  "Fatty acids, total monounsaturated": "\u00c1cidos grasos, monoinsaturados totales",
  "14:1": "14:1",
  "15:1": "15:1",
  "16:1 undifferentiated": "16:1 indiferenciado",
  "16:1 c": "16:1 c",
  "16:1 t": "16:1 t",
  "17:01": "17:01",
  "18:1 undifferentiated": "18:1 indiferenciado",
  "18:1 c": "18:1 c",
  "18:1 t": "18:1 t",
  "20:01": "20:01",
  "22:1 undifferentiated": "22:1 indiferenciado",
  "22:1 c": "22:1 c",
  "22:1 t": "22:1 t",
  "24:1 c": "24:1 c",
  "Fatty acids, total polyunsaturated": "\u00c1cidos grasos, poliinsaturados totales",
  "18:2 undifferentiated": "18:2 indiferenciado",
  "18:2 n-6 c,c": "18:2 n-6 c,c",
  "18:2 CLAs": "CLA 18:2",
  "18:2 t not further defined": "18:2 t no se define con m\u00e1s detalle",
  "18:3 undifferentiated": "18:3 indiferenciado",
  "18:3 n-3 c,c,c (ALA)": "18:3 n-3 c,c,c (ALA)",
  "18:3 n-6 c,c,c": "18:3 n-6 c,c,c",
  "18:04": "18:04",
  "20:2 n-6 c,c": "20:2 n-6 c,c",
  "20:3 undifferentiated": "20:3 indiferenciado",
  "20:3 n-3": "20:3 n-3",
  "20:3 n-6": "20:3 n-6",
  "20:4 undifferentiated": "20:4 indiferenciado",
  "20:4 n-3": "20:4 n-3",
  "20:4 n-6": "20:4 n-6",
  "20:5 n-3 (EPA)": "20:5 n-3 (EPA)",
  "22:4": "22:4",
  "22:5 n-3 (DPA)": "22:5 n-3 (DPA)",
  "22:6 n-3 (DHA)": "22:6 n-3 (DHA)",
  "Fatty acids, total trans": "\u00c1cidos grasos, trans totales",
  "Fatty acids, total trans-monoenoic": "\u00c1cidos grasos, trans-monoenoicos totales",
  "Cholesterol": "Colesterol",
  "EPA + DHA undifferentiated": "EPA + DHA sin diferenciar",
  "Amino Acids": "Amino\u00e1cidos",
  "Tryptophan": "Tript\u00f3fano",
  "Threonine": "Treonina",
  "Isoleucine": "Isoleucina",
  "Leucine": "Leucina",
  "Lysine": "Lisina",
  "Methionine": "Metionina",
  "Cystine": "Cistina",
  "Phenylalanine": "fenilalanina",
  "Tyrosine": "Tirosina",
  "Valine": "Valina",
  "Arginine": "Arginina",
  "Histidine": "Histidina",
  "Alanine": "Alanina",
  "Aspartic acid": "\u00c1cido asp\u00e1rtico",
  "Glutamic acid": "\u00c1cido glut\u00e1mico",
  "Glycine": "Glicina",
  "Proline": "Prolina",
  "Serine": "Serina",
  "Hydroxyproline": "Hidroxiprolina",
  "Taurine": "Taurina",
  "Linoleic acid *": "\u00c1cido linoleico *",
  "Alpha-Linolenic Acid *": "\u00c1cido alfa-linol\u00e9nico*",
  "Arachidonic Acid *": "\u00c1cido araquid\u00f3nico *",
  "Vitamin D (D2 + D3)": "Vitamina D (D2 + D3)",
  "Total Vitamin D3": "Vitamina D3 total",
  "Omega 6 unspecified": "Omega 6 sin especificar",
  "Omega 3 unspecified": "Omega 3 sin especificar"
}
`)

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
	food, err := s.apiClient.FoodById(fdcId)
	if err != nil {
		return nil, err
	}
	description, err := s.translateClient.Translate(food.Description, "en", "es")
	if err != nil {
		return nil, err
	}
	translatedFood := &models.Food{Description: description, FdcID: food.FdcID, Nutrients: make(map[string]float32)}
	dict := Dictionary{}
	err = json.Unmarshal(body, &dict)
	if err != nil {
		log.Fatal(err.Error())
	}
	for k, v := range food.Nutrients {
		if strings.Contains(k, ":") {
			translatedFood.Nutrients[k] = v
			continue
		}
		translatedKey := dict[k]
		translatedFood.Nutrients[translatedKey] = v
	}
	return translatedFood, nil
}
