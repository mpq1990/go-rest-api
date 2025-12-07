package routes

import (
	"net/http"
	"strconv"

	"example.com/rest-app/models"
	"github.com/gin-gonic/gin"
)

func RegisterForEvent(context *gin.Context) {
	userID := context.GetInt64("userID")
	eventID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse event id"})
		return
	}

	event, err := models.GetEventById(eventID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch event"})
		return
	}

	err = event.Register(userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not register"})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": "Registered!"})
}

func CancelRegisteration(context *gin.Context) {
	userID := context.GetInt64("userID")
	eventID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse event id"})
		return
	}

	var event models.Event
	event.ID = eventID
	err = event.CancelRegisteration(userID)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not cancel registeration"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "de-registered!"})
}
