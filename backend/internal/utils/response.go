package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func SuccessResponse(ctx *gin.Context, statusCode int, message string, data interface{}) {
	ctx.JSON(statusCode, gin.H{
		"success": true,
		"message": message,
		"data":    data,
	})
}

func ErrorResponse(ctx *gin.Context, statusCode int, message string) {
	ctx.JSON(statusCode, gin.H{
		"success": false,
		"message": message,
	})
}

func BadRequest(ctx *gin.Context, message string) {
	ErrorResponse(ctx, http.StatusBadRequest, message)
}

func Unauthorized(ctx *gin.Context, message string) {
	ErrorResponse(ctx, http.StatusUnauthorized, message)
}

func NotFound(ctx *gin.Context, message string) {
	ErrorResponse(ctx, http.StatusNotFound, message)
}