package user

type UserInput struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Age      int    `json:"age"`
	Bio      string `json:"bio"`
	Phone    string `json:"phone"`
	JobTitle string `json:"job_title"`
	Password string `json:"password,omitempty"`
}

type ProfileInput struct {
	Name     string `json:"name"`
	Bio      string `json:"bio"`
	Phone    string `json:"phone"`
	JobTitle string `json:"job_title"`
}

type ListFilters struct {
	RoleID int
}

type Role struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type User struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Username  string  `json:"username"`
	Email     string  `json:"email"`
	Age       int     `json:"age"`
	Bio       string  `json:"bio"`
	AvatarURL *string `json:"avatar_url,omitempty"`
	Phone     string  `json:"phone"`
	JobTitle  string  `json:"job_title"`
	Roles     []Role  `json:"roles"`
}
