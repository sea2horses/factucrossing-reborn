package models

type User struct {
	BaseModel           /* embed base model! */
	Username     string `json:"username" binding:"required"`
	FirstName    string `json:"first_name" binding:"required"`
	LastName     string `json:"last_name" binding:"required"`
	PasswordHash []byte `json:"-"`
}

type Login struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
