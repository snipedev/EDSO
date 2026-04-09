package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/snipedev/edso-ingestion/pkg/models"
)

type IngestionHandler struct {
}

func NewIngestionHandler() *IngestionHandler {
	return &IngestionHandler{}
}

func (h *IngestionHandler) Handle(c *gin.Context) {
	var event models.Event
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(400, gin.H{"error": "invalid payload"})
		return
	}

	c.JSON(200, gin.H{
		"status":     "accepted",
		"message-id": event.ID,
	})
}
