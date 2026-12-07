package models

import (
	"encoding/json"

	"github.com/go-playground/validator/v10"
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

func (r Role) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

type User struct {
	BaseModel           /* embed base model! */
	Username     string `json:"username" binding:"required"`
	FirstName    string `json:"first_name" binding:"required"`
	LastName     string `json:"last_name" binding:"required"`
	PasswordHash []byte `json:"-"`
	Role         Role   `json:"role"`
}

type LoginRequest struct {
	Username string `json:"username" validate:"min=5" binding:"required"`
	Password string `json:"password" validate:"min=8" binding:"required"`
}

func (lr *LoginRequest) Validate(v *validator.Validate) error {
	return v.Struct(lr)
}
