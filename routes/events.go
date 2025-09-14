package routes

import (
	"fmt"
	"net/http"
	"rest/api-app/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func getEvent(context *gin.Context) {
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err,
			"message": "Failed to convert to integer while get by Id request"})
		return
	}
	event, err := models.GetEventById(eventId)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err})
		return
	}
	context.JSON(http.StatusOK, event)
}
func getEvents(context *gin.Context) {
	events, err := models.GetAllEvents()
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err})
		return
	}
	fmt.Println(context.Request.Body)
	context.JSON(http.StatusOK, events)
}
func createEvents(context *gin.Context) {

	var event models.Event
	err := context.ShouldBindJSON(&event)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err})
		return
	}
	event.ID = 1
	event.UserID = context.GetInt64("userId")
	err = event.Save()
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err})
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": "Event Created!", "event": event})
}
func UpdateEvent(context *gin.Context) {
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err,
			"message": "Failed to convert to integer while get by Id request"})
		return
	}
	event, err := models.GetEventById(eventId)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err,
			"message": "Failed while getting the event by id"})
		return
	}
	UserID := context.GetInt64("userId")
	if event.UserID != UserID {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized to update event"})
		return
	}
	var updateEvent models.Event
	err = context.ShouldBindJSON(&updateEvent)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err, "message": "Error while bind the update data"})
		return
	}
	updateEvent.ID = eventId
	err = updateEvent.Update()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err, "message": "Error while update data"})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "Event update successfull"})

}
func deleteEvent(context *gin.Context) {
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err,
			"message": "Failed to convert to integer while get by Id request"})
		return
	}
	event, err := models.GetEventById(eventId)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err,
			"message": "Failed while getting the event by id"})
		return
	}
	if event == nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "No event found with the id: "})
		return
	}
	UserID := context.GetInt64("userId")
	if event.UserID != UserID {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized to delete an event"})
		return
	}
	err = event.DeleteById()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err, "message": "Error while delete event"})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "Event deleted successfull"})
}
