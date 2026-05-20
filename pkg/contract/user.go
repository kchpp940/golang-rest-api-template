package contract

type UserDTO struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginToken struct {
	Token string `json:"token"`
}

type RegisterSuccess struct {
	Message string `json:"message"`
}

type HealthOK struct {
	Data string `json:"data"`
}
