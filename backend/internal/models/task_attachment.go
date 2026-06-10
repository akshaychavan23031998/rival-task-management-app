package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TaskAttachment struct {
	ID       string `gorm:"type:uuid;primaryKey" json:"id"`
	TaskID   string `gorm:"type:uuid;not null;index" json:"taskId"`
	Task     Task   `gorm:"foreignKey:TaskID" json:"task,omitempty"`
	FileName string `gorm:"type:varchar(255);not null" json:"fileName"`
	FileURL  string `gorm:"type:text;not null" json:"fileUrl"`
	FileType string `gorm:"type:varchar(100)" json:"fileType"`
	PublicID string `gorm:"type:varchar(255)" json:"publicId"`

	CreatedAt time.Time `json:"createdAt"`
}

func (attachment *TaskAttachment) BeforeCreate(tx *gorm.DB) error {
	if attachment.ID == "" {
		attachment.ID = uuid.New().String()
	}

	return nil
}
