package models

type UserData struct {
	ID           int    `json:"id"`
	UserRole     Role   `json:"role"`
	Email        string `json:"email"`
	UserName     string `json:"username"`
	PasswordHash string `json:"-"`
}

type RegisterUserRequest struct {
	UserName string `json:"username"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Email    string `json:"email"`
}
