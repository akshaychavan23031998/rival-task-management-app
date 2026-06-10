package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ActivityLog struct {
	ID       string `gorm:"type:uuid;primaryKey" json:"id"`
	TaskID   string `gorm:"type:uuid;not null;index" json:"taskId"`
	Task     Task   `gorm:"foreignKey:TaskID" json:"task,omitempty"`
	UserID   string `gorm:"type:uuid;not null;index" json:"userId"`
	User     User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Action   string `gorm:"type:varchar(100);not null" json:"action"`
	OldValue string `gorm:"type:text" json:"oldValue"`
	NewValue string `gorm:"type:text" json:"newValue"`

	CreatedAt time.Time `json:"createdAt"`
}

func (log *ActivityLog) BeforeCreate(tx *gorm.DB) error {
	if log.ID == "" {
		log.ID = uuid.New().String()
	}

	return nil
}
