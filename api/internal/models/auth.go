package models

import "encoding/json"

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

type Login struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
