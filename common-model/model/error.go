package model

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// OfError - an APIError constructor
func OfError(code string, message string) APIError {
	return APIError{
		Code:    code,
		Message: message,
	}
}
