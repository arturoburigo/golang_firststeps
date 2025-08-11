package main

import (
	"pizza/internal/data"
	"pizza/internal/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	data.LoadPizzas()
	router := gin.Default()
	router.GET("/pizzas", handler.GetPizzas)
	router.POST("/pizzas", handler.CreatePizza)
	router.GET("/pizzas/:id", handler.GetPizzasById)
	router.PUT("/pizzas/:id", handler.UpdatePizzaById)
	router.DELETE("/pizzas/:id", handler.DeletePizzaById)
	router.POST("/pizzas/:id/review", handler.AddReview)
	router.Run()
}
