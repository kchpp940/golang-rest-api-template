package contract

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginToken struct {
	Token string `json:"token"`
}

type LoginResponse struct {
	Data LoginToken `json:"data"`
}

type RegisterSuccess struct {
	Message string `json:"message"`
}

type RegisterResponse struct {
	Data RegisterSuccess `json:"data"`
}
