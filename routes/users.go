package routes

import (
	"net/http"
	"rest/api-app/models"
	"rest/api-app/utils"

	"github.com/gin-gonic/gin"
)

func signup(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err})
		return
	}
	err = user.Save()
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err, "message": "Could not save the User!"})
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": "Event Created!", "event": user})
}
func login(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err, "message": "entered login details are not correcr"})
		return
	}
	err = user.ValidateUsersCred()
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
		return
	}
	token, _ := utils.GenerateToken(user.Email, user.ID)
	context.JSON(http.StatusOK, gin.H{"message": "Login Successful!", "token": token})

}
