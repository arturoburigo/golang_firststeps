package services

import (
	"errors"
	"pizza/internal/models"
)

func ValidatePizzaPrice(pizza *models.Pizzas) error {
	if pizza.Price < 0 {
		return errors.New("price can't be negative")
	}
	return nil

}
