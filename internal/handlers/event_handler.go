package handler

import (
	"encoding/json"
	"net/http"

	awsclient "github.com/Amnajaved02/go-aws-notifier/internal/aws"
	"github.com/Amnajaved02/go-aws-notifier/internal/dto"
	"github.com/gin-gonic/gin"
)

type EventHandler struct {
	sqsClient   *awsclient.SQSClient
}

func NewEventHandler(sqs *awsclient.SQSClient) *EventHandler {
    return &EventHandler{
		sqsClient:   sqs,
	}
}

func (h *EventHandler) EnqueueEvent(c *gin.Context) {
	var req dto.EventRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convert event to JSON
	eventJSON, err := json.Marshal(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to serialize event"})
		return
	}

	// Send to SQS
	if err := h.sqsClient.SendMessage(string(eventJSON)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message": "event queued successfully",
	})
	return
}