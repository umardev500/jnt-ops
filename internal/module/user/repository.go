package user

import "context"

// Repository defines the data operations used by the user service.
type Repository interface {
	Hello(context.Context) (string, error)
}
