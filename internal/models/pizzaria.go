package models

type Pizzas struct {
	Id      int      `json:"id"`
	Name    string   `json:"name"`
	Price   float64  `json:"price"`
	Reviews []Review `json:"reviews"`
}
