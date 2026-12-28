package auth

import "time"

type LoginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type TokenResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	SessionID    string    `json:"session_id"`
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

type NewSession struct {
	SessionID string
	UserID    int
	IPAddress string
	UserAgent string
	ExpiresAt time.Time
}

type LoginSession struct {
	ID            int                 `json:"id"`
	SessionID     string              `json:"session_id"`
	UserID        int                 `json:"user_id"`
	User          SessionUserSummary  `json:"user"`
	IPAddress     *string             `json:"ip_address,omitempty"`
	UserAgent     *string             `json:"user_agent,omitempty"`
	LoggedInAt    time.Time           `json:"logged_in_at"`
	ExpiresAt     time.Time           `json:"expires_at"`
	LoggedOutAt   *time.Time          `json:"logged_out_at,omitempty"`
	LoggedOutByID *int                `json:"logged_out_by_id,omitempty"`
	LoggedOutBy   *SessionUserSummary `json:"logged_out_by,omitempty"`
	LogoutReason  string              `json:"logout_reason,omitempty"`
	Active        bool                `json:"active"`
}

type SessionFilters struct {
	Active *bool
	Query  string
}

type SessionUserSummary struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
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
