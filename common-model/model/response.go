package model

type APIResponse[T any] struct {
	Data *T `json:"data,omitempty"`
}

// OfResponse - ab APIResponse constructor
func OfResponse[T any](data T) APIResponse[T] {
	return APIResponse[T]{
		Data: &data,
	}
}
