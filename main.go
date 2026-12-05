package main

import (
	"cspractical-5/internal/database"
	"cspractical-5/internal/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	db := database.InitDB()

	router := gin.Default()

	incidents := router.Group("/api/v1/incidents")
	{
		incidents.POST("", handler.CreateIncident(db))
		incidents.GET("", handler.GetIncidents(db))
	}

	router.Run(":8080")
}
