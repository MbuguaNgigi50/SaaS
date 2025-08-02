// internal/models/user.go
package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	BaseModel
	FirstName string     `json:"first_name" gorm:"not null" validate:"required,min=2,max=50"`
	LastName  string     `json:"last_name" gorm:"not null" validate:"required,min=2,max=50"`
	Email     string     `json:"email" gorm:"uniqueIndex;not null" validate:"required,email"`
	Password  string     `json:"-" gorm:"not null" validate:"required,min=8"`
	TenantID  uuid.UUID  `json:"tenant_id" gorm:"type:uuid;not null"`
	IsActive  bool       `json:"is_active" gorm:"default:true"`
	LastLogin *time.Time `json:"last_login,omitempty"`
}

type UserRegistrationRequest struct {
	FirstName string `json:"first_name" validate:"required,min=2,max=50"`
	LastName  string `json:"last_name" validate:"required,min=2,max=50"`
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
}

type UserLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type AuthResponse struct {
	User         *User  `json:"user"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}
