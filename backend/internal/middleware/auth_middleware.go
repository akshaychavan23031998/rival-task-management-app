package middleware

import (
	"rival-task-management-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token, err := ctx.Cookie("token")
		if err != nil || token == "" {
			utils.Unauthorized(ctx, "Authentication required")
			ctx.Abort()
			return
		}

		claims, err := utils.ValidateToken(token)
		if err != nil {
			utils.Unauthorized(ctx, "Invalid or expired token")
			ctx.Abort()
			return
		}

		ctx.Set("userId", claims.UserID)
		ctx.Set("userRole", claims.Role)

		ctx.Next()
	}
}
