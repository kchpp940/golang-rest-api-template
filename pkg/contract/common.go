package contract

type HealthOK struct {
	Data string `json:"data"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
