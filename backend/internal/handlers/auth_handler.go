package handlers

import (
	"net/http"
	"strings"

	"rival-task-management-backend/internal/database"
	"rival-task-management-backend/internal/models"
	"rival-task-management-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

type SignupRequest struct {
	Name     string `json:"name" binding:"required,min=2"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func Signup(ctx *gin.Context) {
	var req SignupRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, "Please provide valid name, email and password")
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	var existingUser models.User
	if err := database.DB.Where("email = ?", email).First(&existingUser).Error; err == nil {
		utils.BadRequest(ctx, "User already exists with this email")
		return
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	user := models.User{
		Name:     strings.TrimSpace(req.Name),
		Email:    email,
		Password: hashedPassword,
		Role:     models.RoleUser,
	}

	if err := database.DB.Create(&user).Error; err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to create user")
		return
	}

	token, err := utils.GenerateToken(user.ID, string(user.Role))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	setAuthCookie(ctx, token)

	utils.SuccessResponse(ctx, http.StatusCreated, "Signup successful", gin.H{
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

func Login(ctx *gin.Context) {
	var req LoginRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, "Please provide valid email and password")
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	var user models.User
	if err := database.DB.Where("email = ?", email).First(&user).Error; err != nil {
		utils.Unauthorized(ctx, "Invalid email or password")
		return
	}

	if !utils.ComparePassword(user.Password, req.Password) {
		utils.Unauthorized(ctx, "Invalid email or password")
		return
	}

	token, err := utils.GenerateToken(user.ID, string(user.Role))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	setAuthCookie(ctx, token)

	utils.SuccessResponse(ctx, http.StatusOK, "Login successful", gin.H{
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

func Logout(ctx *gin.Context) {
	ctx.SetCookie("token", "", -1, "/", "", false, true)

	utils.SuccessResponse(ctx, http.StatusOK, "Logout successful", nil)
}

func Me(ctx *gin.Context) {
	userID := ctx.GetString("userId")

	var user models.User
	if err := database.DB.First(&user, "id = ?", userID).Error; err != nil {
		utils.Unauthorized(ctx, "User not found")
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "User fetched successfully", gin.H{
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

func setAuthCookie(ctx *gin.Context, token string) {
	ctx.SetCookie(
		"token",
		token,
		7*24*60*60,
		"/",
		"",
		false,
		true,
	)
}
