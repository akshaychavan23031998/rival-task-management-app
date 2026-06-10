package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"rival-task-management-backend/internal/database"
	"rival-task-management-backend/internal/models"
	"rival-task-management-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

type CreateTaskRequest struct {
	Title       string `json:"title" binding:"required,min=3"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
	DueDate     string `json:"dueDate"`
}

type UpdateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
	DueDate     string `json:"dueDate"`
}

func CreateTask(ctx *gin.Context) {
	userID := ctx.GetString("userId")

	var req CreateTaskRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, "Title must be at least 3 characters")
		return
	}

	status := normalizeStatus(req.Status)
	priority := normalizePriority(req.Priority)

	if !isValidStatus(status) {
		utils.BadRequest(ctx, "Invalid task status")
		return
	}

	if !isValidPriority(priority) {
		utils.BadRequest(ctx, "Invalid task priority")
		return
	}

	var dueDate *time.Time
	if strings.TrimSpace(req.DueDate) != "" {
		parsedDate, err := time.Parse("2006-01-02", req.DueDate)
		if err != nil {
			utils.BadRequest(ctx, "Due date must be in YYYY-MM-DD format")
			return
		}
		dueDate = &parsedDate
	}

	task := models.Task{
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		Status:      models.TaskStatus(status),
		Priority:    models.TaskPriority(priority),
		DueDate:     dueDate,
		UserID:      userID,
	}

	if err := database.DB.Create(&task).Error; err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to create task")
		return
	}

	createActivityLog(task.ID, userID, "TASK_CREATED", "", task.Title)

	utils.SuccessResponse(ctx, http.StatusCreated, "Task created successfully", gin.H{
		"task": task,
	})
}

func GetTasks(ctx *gin.Context) {
	userID := ctx.GetString("userId")

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "5"))

	if page < 1 {
		page = 1
	}

	if limit < 1 || limit > 50 {
		limit = 5
	}

	offset := (page - 1) * limit

	status := strings.ToUpper(strings.TrimSpace(ctx.Query("status")))
	search := strings.TrimSpace(ctx.Query("search"))
	sortBy := ctx.DefaultQuery("sortBy", "createdAt")
	order := strings.ToLower(ctx.DefaultQuery("order", "desc"))

	query := database.DB.Model(&models.Task{}).Where("user_id = ?", userID)

	if status != "" && status != "ALL" {
		if !isValidStatus(status) {
			utils.BadRequest(ctx, "Invalid status filter")
			return
		}

		query = query.Where("status = ?", status)
	}

	if search != "" {
		query = query.Where("LOWER(title) LIKE ?", "%"+strings.ToLower(search)+"%")
	}

	var total int64
	query.Count(&total)

	orderBy := buildOrderBy(sortBy, order)

	var tasks []models.Task
	if err := query.Order(orderBy).Limit(limit).Offset(offset).Find(&tasks).Error; err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to fetch tasks")
		return
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	utils.SuccessResponse(ctx, http.StatusOK, "Tasks fetched successfully", gin.H{
		"tasks": tasks,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": totalPages,
		},
	})
}

func GetTaskByID(ctx *gin.Context) {
	userID := ctx.GetString("userId")
	taskID := ctx.Param("id")

	var task models.Task
	if err := database.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		utils.NotFound(ctx, "Task not found")
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "Task fetched successfully", gin.H{
		"task": task,
	})
}

func UpdateTask(ctx *gin.Context) {
	userID := ctx.GetString("userId")
	taskID := ctx.Param("id")

	var task models.Task
	if err := database.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		utils.NotFound(ctx, "Task not found")
		return
	}

	var req UpdateTaskRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, "Invalid task data")
		return
	}

	oldStatus := string(task.Status)

	if strings.TrimSpace(req.Title) != "" {
		if len(strings.TrimSpace(req.Title)) < 3 {
			utils.BadRequest(ctx, "Title must be at least 3 characters")
			return
		}
		task.Title = strings.TrimSpace(req.Title)
	}

	if req.Description != "" {
		task.Description = strings.TrimSpace(req.Description)
	}

	if req.Status != "" {
		status := normalizeStatus(req.Status)
		if !isValidStatus(status) {
			utils.BadRequest(ctx, "Invalid task status")
			return
		}
		task.Status = models.TaskStatus(status)
	}

	if req.Priority != "" {
		priority := normalizePriority(req.Priority)
		if !isValidPriority(priority) {
			utils.BadRequest(ctx, "Invalid task priority")
			return
		}
		task.Priority = models.TaskPriority(priority)
	}

	if req.DueDate != "" {
		parsedDate, err := time.Parse("2006-01-02", req.DueDate)
		if err != nil {
			utils.BadRequest(ctx, "Due date must be in YYYY-MM-DD format")
			return
		}
		task.DueDate = &parsedDate
	}

	if err := database.DB.Save(&task).Error; err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to update task")
		return
	}

	if oldStatus != string(task.Status) {
		createActivityLog(task.ID, userID, "STATUS_UPDATED", oldStatus, string(task.Status))
	} else {
		createActivityLog(task.ID, userID, "TASK_UPDATED", "", task.Title)
	}

	utils.SuccessResponse(ctx, http.StatusOK, "Task updated successfully", gin.H{
		"task": task,
	})
}

func DeleteTask(ctx *gin.Context) {
	userID := ctx.GetString("userId")
	taskID := ctx.Param("id")

	var task models.Task
	if err := database.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		utils.NotFound(ctx, "Task not found")
		return
	}

	tx := database.DB.Begin()

	if err := tx.Where("task_id = ?", taskID).Delete(&models.ActivityLog{}).Error; err != nil {
		tx.Rollback()
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to delete task activity logs")
		return
	}

	if err := tx.Where("task_id = ?", taskID).Delete(&models.TaskAttachment{}).Error; err != nil {
		tx.Rollback()
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to delete task attachments")
		return
	}

	if err := tx.Delete(&task).Error; err != nil {
		tx.Rollback()
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to delete task")
		return
	}

	tx.Commit()

	utils.SuccessResponse(ctx, http.StatusOK, "Task deleted successfully", nil)
}

func MarkTaskComplete(ctx *gin.Context) {
	userID := ctx.GetString("userId")
	taskID := ctx.Param("id")

	var task models.Task
	if err := database.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		utils.NotFound(ctx, "Task not found")
		return
	}

	oldStatus := string(task.Status)
	task.Status = models.StatusCompleted

	if err := database.DB.Save(&task).Error; err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to mark task as complete")
		return
	}

	createActivityLog(task.ID, userID, "TASK_COMPLETED", oldStatus, string(task.Status))

	utils.SuccessResponse(ctx, http.StatusOK, "Task marked as completed", gin.H{
		"task": task,
	})
}

func GetTaskActivity(ctx *gin.Context) {
	userID := ctx.GetString("userId")
	taskID := ctx.Param("id")

	var task models.Task
	if err := database.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		utils.NotFound(ctx, "Task not found")
		return
	}

	var logs []models.ActivityLog
	if err := database.DB.Where("task_id = ?", taskID).Order("created_at desc").Find(&logs).Error; err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "Failed to fetch activity logs")
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "Activity logs fetched successfully", gin.H{
		"logs": logs,
	})
}

func normalizeStatus(status string) string {
	status = strings.ToUpper(strings.TrimSpace(status))

	if status == "" {
		return string(models.StatusTodo)
	}

	return status
}

func normalizePriority(priority string) string {
	priority = strings.ToUpper(strings.TrimSpace(priority))

	if priority == "" {
		return string(models.PriorityMedium)
	}

	return priority
}

func isValidStatus(status string) bool {
	return status == string(models.StatusTodo) ||
		status == string(models.StatusInProgress) ||
		status == string(models.StatusCompleted)
}

func isValidPriority(priority string) bool {
	return priority == string(models.PriorityLow) ||
		priority == string(models.PriorityMedium) ||
		priority == string(models.PriorityHigh)
}

func buildOrderBy(sortBy string, order string) string {
	if order != "asc" {
		order = "desc"
	}

	switch sortBy {
	case "dueDate":
		return "due_date " + order
	case "priority":
		if order == "asc" {
			return "CASE priority WHEN 'LOW' THEN 1 WHEN 'MEDIUM' THEN 2 WHEN 'HIGH' THEN 3 END asc"
		}
		return "CASE priority WHEN 'HIGH' THEN 1 WHEN 'MEDIUM' THEN 2 WHEN 'LOW' THEN 3 END asc"
	default:
		return "created_at " + order
	}
}

func createActivityLog(taskID string, userID string, action string, oldValue string, newValue string) {
	log := models.ActivityLog{
		TaskID:   taskID,
		UserID:   userID,
		Action:   action,
		OldValue: oldValue,
		NewValue: newValue,
	}

	database.DB.Create(&log)
}
