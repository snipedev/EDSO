package main

import (
	"github.com/gin-gonic/gin"
	"github.com/snipedev/edso-ingestion/internals/handlers"
)

func main() {
	ingestionHandler := handlers.NewIngestionHandler()

	r := gin.Default()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	api := r.Group("/api/v1")
	{
		api.POST("/ingest", ingestionHandler.Handle)
	}

	r.Run(":8080")
}
