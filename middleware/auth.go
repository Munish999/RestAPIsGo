package middleware

import (
	"net/http"
	"rest/api-app/utils"

	"github.com/gin-gonic/gin"
)

func Authenticate(context *gin.Context) {
	token := context.Request.Header.Get("Authorization")
	if token == "" {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized to create an event"})
		return
	}
	check, uid, err := utils.ValidateTOken(token)
	if !check {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized to acreate an event",
			"error": err})
		return
	}
	context.Set("userId", uid)
	context.Next()
}
