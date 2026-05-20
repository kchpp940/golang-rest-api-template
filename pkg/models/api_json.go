package models

// HealthOKBody documents GET /api/v1/ 200 JSON (standard success envelope).
type HealthOKBody struct {
	Data string `json:"data"`
}

// LoginAPIResponse documents POST /login 200 JSON.
type LoginAPIResponse struct {
	Data LoginResponse `json:"data"`
}

// RegisterAPIResponse documents POST /register 201 JSON.
type RegisterAPIResponse struct {
	Data RegisterResponse `json:"data"`
}

// ProfileAPIResponse documents GET /me 200 JSON.
type ProfileAPIResponse struct {
	Data UserResponse `json:"data"`
}
