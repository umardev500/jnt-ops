package auth

import "context"

type Repository interface {
	FindCredentialsByUsername(context.Context, string) (UserCredentials, error)
	FindCurrentUser(context.Context, int) (CurrentUserResponse, error)
}
