package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TaskStatus string

const (
	StatusTodo       TaskStatus = "TODO"
	StatusInProgress TaskStatus = "IN_PROGRESS"
	StatusCompleted  TaskStatus = "COMPLETED"
)

type TaskPriority string

const (
	PriorityLow    TaskPriority = "LOW"
	PriorityMedium TaskPriority = "MEDIUM"
	PriorityHigh   TaskPriority = "HIGH"
)

type Task struct {
	ID          string       `gorm:"type:uuid;primaryKey" json:"id"`
	Title       string       `gorm:"type:varchar(150);not null" json:"title"`
	Description string       `gorm:"type:text" json:"description"`
	Status      TaskStatus   `gorm:"type:varchar(30);default:'TODO';not null;index" json:"status"`
	Priority    TaskPriority `gorm:"type:varchar(20);default:'MEDIUM';not null;index" json:"priority"`
	DueDate     *time.Time   `json:"dueDate"`

	UserID string `gorm:"type:uuid;not null;index" json:"userId"`
	User   User   `gorm:"foreignKey:UserID" json:"user,omitempty"`

	Attachments  []TaskAttachment `gorm:"foreignKey:TaskID" json:"attachments,omitempty"`
	ActivityLogs []ActivityLog    `gorm:"foreignKey:TaskID" json:"activityLogs,omitempty"`

	CreatedAt time.Time `gorm:"index" json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (task *Task) BeforeCreate(tx *gorm.DB) error {
	if task.ID == "" {
		task.ID = uuid.New().String()
	}

	return nil
}