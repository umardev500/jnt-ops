package auth

import "time"

type LoginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type TokenResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type RefreshInput struct {
	RefreshToken string `json:"refresh_token"`
}

type UserCredentials struct {
	ID           int
	Email        string
	Username     string
	PasswordHash string
}

type CurrentUser struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Username  string  `json:"username"`
	Email     string  `json:"email"`
	AvatarURL *string `json:"avatar_url,omitempty"`
	Bio       string  `json:"bio"`
	Phone     string  `json:"phone"`
	JobTitle  string  `json:"job_title"`
}

type RoleSummary struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type CurrentUserResponse struct {
	User        CurrentUser   `json:"user"`
	Roles       []RoleSummary `json:"roles"`
	Permissions []string      `json:"permissions"`
}
