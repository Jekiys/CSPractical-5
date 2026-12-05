package handler

import (
	"errors"
	"net/http"

	"cspractical-5/internal/domain"
	"cspractical-5/internal/dto"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

func CreateIncident(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input dto.CreateIncidentDTO

		if err := c.ShouldBindJSON(&input); err != nil {
			var validationErrors validator.ValidationErrors

			if errors.As(err, &validationErrors) {
				fields := make(map[string]string)

				for _, e := range validationErrors {
					fields[e.Field()] = e.Tag()
				}

				c.JSON(http.StatusBadRequest, gin.H{
					"error":  "Validation failed",
					"fields": fields,
				})
			} else {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": err.Error(),
				})
			}
			return
		}

		incident := domain.Incident{
			Title:       input.Title,
			Description: input.Description,
			Priority:    input.Priority,
			Status:      "open",
		}

		if err := db.Create(&incident).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to create incident",
			})
			return
		}

		c.JSON(http.StatusCreated, incident)
	}
}

func GetIncidents(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		incidents := []domain.Incident{}

		if err := db.Find(&incidents).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to get incidents",
			})
			return
		}

		c.JSON(http.StatusOK, incidents)
	}
}
