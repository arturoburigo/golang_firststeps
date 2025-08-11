package handler

import (
	"net/http"
	"pizza/internal/data"
	"pizza/internal/models"
	"pizza/services"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetPizzas(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"pizzas": data.Pizzas,
	})
}

func CreatePizza(c *gin.Context) {
	var newPizza models.Pizzas
	if err := c.ShouldBindJSON(&newPizza); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := services.ValidatePizzaPrice(&newPizza); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	newPizza.Id = len(data.Pizzas) + 1
	data.Pizzas = append(data.Pizzas, newPizza)
	c.JSON(http.StatusCreated, newPizza)
	data.SavePizzas()
}

func GetPizzasById(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error()})
		return
	}
	for _, p := range data.Pizzas {
		if p.Id == id {
			c.JSON(http.StatusOK, p)
			return
		}
	}
	c.JSON(http.StatusBadRequest, gin.H{"message": "pizza not found :( "})
}

func DeletePizzaById(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error()})
		return
	}
	for i, p := range data.Pizzas {
		if p.Id == id {
			data.Pizzas = append(data.Pizzas[:i], data.Pizzas[i+1:]...)
			data.SavePizzas()
			c.JSON(http.StatusCreated, gin.H{
				"message": "successfuly deleted"})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "pizza not found"})
}

func UpdatePizzaById(c *gin.Context) {
	idParam := c.Param("id")
	var updatePizza models.Pizzas
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error()})
		return
	}

	if err := c.ShouldBindJSON(&updatePizza); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := services.ValidatePizzaPrice(&updatePizza); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	for i, p := range data.Pizzas {
		if p.Id == id {
			data.Pizzas[i] = updatePizza
			data.Pizzas[i].Id = id
			c.JSON(http.StatusCreated, gin.H{
				"message": "successfuly updated"})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "pizza not found"})
}
