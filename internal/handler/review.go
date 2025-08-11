package handler

import (
	"net/http"
	"pizza/internal/data"
	"pizza/internal/models"
	"pizza/services"
	"strconv"

	"github.com/gin-gonic/gin"
)

func AddReview(c *gin.Context) {
	idParam := c.Param("id")
	var newReview models.Review
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error()})
		return
	}
	if err := c.ShouldBindJSON(&newReview); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	for i, p := range data.Pizzas {
		if p.Id == id {
			if err :=services.ValidateRatingRange(&newReview); err != nil {
				c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
				return
			}

			p.Reviews = append(p.Reviews, newReview)
			data.Pizzas[i] = p
			data.SavePizzas()
			c.JSON(http.StatusCreated, gin.H{"message": "review added"})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "pizza not found"})
}
