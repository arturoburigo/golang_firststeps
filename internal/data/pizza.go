package data

import (
	"encoding/json"
	"fmt"
	"os"
	"pizza/internal/models"
)

var Pizzas []models.Pizzas

func LoadPizzas() {
	file, err := os.Open("data/pizzas.json")
	if err != nil {
		fmt.Println("Erro file", err)
		return
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&Pizzas); err != nil {
		fmt.Println("Error decoding JSON: ", err)
	}
}

func SavePizzas() {
	file, err := os.Create("data/pizzas.json")
	if err != nil {
		fmt.Println("Erro file", err)
		return
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	if err := encoder.Encode(&Pizzas); err != nil {
		fmt.Println("Error encoding JSON: ", err)
	}
}
