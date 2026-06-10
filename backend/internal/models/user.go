package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRole string

const (
	RoleUser  UserRole = "USER"
	RoleAdmin UserRole = "ADMIN"
)

type User struct {
	ID       string   `gorm:"type:uuid;primaryKey" json:"id"`
	Name     string   `gorm:"type:varchar(100);not null" json:"name"`
	Email    string   `gorm:"type:varchar(150);uniqueIndex;not null" json:"email"`
	Password string   `gorm:"not null" json:"-"`
	Role     UserRole `gorm:"type:varchar(20);default:'USER';not null" json:"role"`

	Tasks []Task `gorm:"foreignKey:UserID" json:"tasks,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (user *User) BeforeCreate(tx *gorm.DB) error {
	if user.ID == "" {
		user.ID = uuid.New().String()
	}

	return nil
}