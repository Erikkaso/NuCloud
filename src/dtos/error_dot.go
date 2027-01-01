package dtos

// Serve apenas para excesso de escrita e repetição no decorator de erros do swag
type ErrorResponse struct {
	Error string `json:"error"`
}
