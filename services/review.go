package services

import (
	"errors"
	"pizza/internal/models"
)

func ValidateRatingRange(review *models.Review) error {
	if review.Rating <= 0 || review.Rating > 5 {
		return errors.New("rating must be beetween 1 and 5")
	}
	return nil
}
