package user_model

type User struct {
	ID        string
	Email     string
	Name      string
	Password  string
	CreatedAt int64
	UpdatedAt int64
}

type RegisterUserInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,password`
}
