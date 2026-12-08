package models

import (
	"encoding/json"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type Role uint8

const (
	USER Role = iota
	ADMIN
)

func (r Role) String() string {
	switch r {
	case USER:
		return "user"
	case ADMIN:
		return "admin"
	default:
		return "unknown"
	}
}

func ParseRole(s string) Role {
	switch s {
	case "user":
		return USER
	case "admin":
		return ADMIN
	default:
		return USER
	}
}

func (r Role) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

func (r *Role) UnmarshalJSON(data []byte) error {
	var rr string
	err := json.Unmarshal(data, &rr)
	if err != nil {
		return err
	}
	*r = ParseRole(rr)
	return nil
}

type User struct {
	BaseModel           /* embed base model! */
	Username     string `gorm:"uniqueIndex" json:"username"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Email        string `gorm:"uniqueIndex" json:"email"`
	Verified     bool   `json:"verified"`
	PasswordHash []byte `json:"-"`
	Role         Role   `json:"role"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required,min=5"`
	Password string `json:"password" binding:"required,min=8"`
}

func (lr *LoginRequest) Validate(v *validator.Validate) error {
	return v.Struct(lr)
}

type RegisterRequest struct {
	Username        string `json:"username" binding:"required,min=5"`
	FirstName       string `json:"first_name" binding:"required,min=4"`
	LastName        string `json:"last_name" binding:"min=4"`
	Email           string `json:"email" binding:"required,email"`
	Password        string `json:"password" binding:"required,min=8"`
	ConfirmPassword string `json:"confirm_password" binding:"required,min=8"`
}

func (rr *RegisterRequest) Validate(v *validator.Validate) error {
	return v.Struct(rr)
}

type TokenVerifications struct {
	UserId    uuid.UUID `gorm:"primaryKey" json:"user_id"`
	Token     []byte    `gorm:"unique" json:"token"` /* hash of the generated numbers! */
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"time"`
}
