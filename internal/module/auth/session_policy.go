package auth

import "context"

type SessionPolicyProvider interface {
	SingleSessionPerUser(context.Context) (bool, error)
}
