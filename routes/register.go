package routes

import (
	"net/http"
	"rest/api-app/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func registerForEvent(context *gin.Context) {
	userId := context.GetInt64("userId")
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err,
			"message": "Failed to convert to integer while get by Id request"})
		return
	}
	event, err := models.GetEventById(eventId)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch event"})
		return
	}
	err = event.Register(userId)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not register the event", "error": err})
		return

	}
	context.JSON(http.StatusOK, gin.H{"message": "Registration successfull"})
}
func cancelRegistration(context *gin.Context) {
	userId := context.GetInt64("userId")
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err,
			"message": "Failed to convert to integer while get by Id request"})
		return
	}
	event, err := models.GetEventById(eventId)
	event.CancelRegistration(userId)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err,
			"message": "Failed to delete the registration"})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "Registration Cancelled"})
}
