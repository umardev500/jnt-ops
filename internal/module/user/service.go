package user

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

var ErrInvalidInput = errors.New("invalid user input")

type Service struct {
	repo    Repository
	uploads AvatarStorage
}

type AvatarStorage interface {
	SaveAvatar(context.Context, int, io.Reader) (string, error)
	Delete(string) error
}

func NewService(repo Repository, uploads AvatarStorage) *Service {
	return &Service{repo: repo, uploads: uploads}
}

func (s *Service) Hello(ctx context.Context) (string, error) {
	return s.repo.Hello(ctx)
}

func (s *Service) List(ctx context.Context, page pagination.Params, filters ListFilters) (pagination.CursorPage[User], error) {
	if filters.RoleID < 0 {
		return pagination.CursorPage[User]{}, fmt.Errorf("%w: role id cannot be negative", ErrInvalidInput)
	}
	entities, err := s.repo.List(ctx, page, filters)
	if err != nil {
		return pagination.CursorPage[User]{}, fmt.Errorf("list users: %w", err)
	}
	result := make([]User, 0, len(entities))
	for _, entity := range entities {
		result = append(result, toUser(entity))
	}
	return pagination.BuildCursor(result, page, func(user User) int { return user.ID }), nil
}

func (s *Service) Get(ctx context.Context, id int) (User, error) {
	if id <= 0 {
		return User{}, fmt.Errorf("%w: id must be a positive integer", ErrInvalidInput)
	}
	entity, err := s.repo.Get(ctx, id)
	if err != nil {
		return User{}, fmt.Errorf("get user %d: %w", id, err)
	}
	return toUser(entity), nil
}

func (s *Service) Create(ctx context.Context, input UserInput) (User, error) {
	if err := validateUserInput(&input, true); err != nil {
		return User{}, err
	}
	passwordHash, err := hashPassword(input.Password)
	if err != nil {
		return User{}, fmt.Errorf("hash user password: %w", err)
	}
	entity, err := s.repo.Create(ctx, input.Name, input.Username, input.Email, input.Age, input.Bio, input.Phone, input.JobTitle, passwordHash)
	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}
	return toUser(entity), nil
}

func (s *Service) Update(ctx context.Context, id int, input UserInput) (User, error) {
	if id <= 0 {
		return User{}, fmt.Errorf("%w: id must be a positive integer", ErrInvalidInput)
	}
	if err := validateUserInput(&input, false); err != nil {
		return User{}, err
	}
	var passwordHash *string
	if input.Password != "" {
		hashed, err := hashPassword(input.Password)
		if err != nil {
			return User{}, fmt.Errorf("hash user password: %w", err)
		}
		passwordHash = &hashed
	}
	entity, err := s.repo.Update(ctx, id, input.Name, input.Username, input.Email, input.Age, input.Bio, input.Phone, input.JobTitle, passwordHash)
	if err != nil {
		return User{}, fmt.Errorf("update user %d: %w", id, err)
	}
	return toUser(entity), nil
}

func (s *Service) UpdateProfile(ctx context.Context, id int, input ProfileInput) (User, error) {
	if id <= 0 {
		return User{}, fmt.Errorf("%w: id must be a positive integer", ErrInvalidInput)
	}
	input.Bio = strings.TrimSpace(input.Bio)
	input.Name = strings.TrimSpace(input.Name)
	input.Phone = strings.TrimSpace(input.Phone)
	input.JobTitle = strings.TrimSpace(input.JobTitle)
	if input.Name == "" || len(input.Name) > 100 {
		return User{}, fmt.Errorf("%w: name is required and must be 100 characters or less", ErrInvalidInput)
	}
	if len(input.Bio) > 500 || len(input.Phone) > 50 || len(input.JobTitle) > 100 {
		return User{}, fmt.Errorf("%w: bio must be 500 characters or less, phone 50, and job title 100", ErrInvalidInput)
	}
	entity, err := s.repo.UpdateProfile(ctx, id, input)
	if err != nil {
		return User{}, fmt.Errorf("update profile for user %d: %w", id, err)
	}
	return toUser(entity), nil
}

func (s *Service) UploadAvatar(ctx context.Context, id int, source io.Reader) (User, error) {
	if id <= 0 {
		return User{}, fmt.Errorf("%w: id must be a positive integer", ErrInvalidInput)
	}
	current, err := s.repo.Get(ctx, id)
	if err != nil {
		return User{}, fmt.Errorf("get user %d before avatar upload: %w", id, err)
	}
	avatarURL, err := s.uploads.SaveAvatar(ctx, id, source)
	if err != nil {
		return User{}, err
	}
	updated, err := s.repo.SetAvatar(ctx, id, avatarURL)
	if err != nil {
		_ = s.uploads.Delete(avatarURL)
		return User{}, fmt.Errorf("save avatar for user %d: %w", id, err)
	}
	if current.AvatarURL != nil {
		_ = s.uploads.Delete(*current.AvatarURL)
	}
	return toUser(updated), nil
}

func (s *Service) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be a positive integer", ErrInvalidInput)
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete user %d: %w", id, err)
	}
	return nil
}

func validateUserInput(input *UserInput, requirePassword bool) error {
	input.Name = strings.TrimSpace(input.Name)
	input.Username = strings.ToLower(strings.TrimSpace(input.Username))
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.Bio = strings.TrimSpace(input.Bio)
	input.Phone = strings.TrimSpace(input.Phone)
	input.JobTitle = strings.TrimSpace(input.JobTitle)
	if input.Name == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if input.Username == "" {
		return fmt.Errorf("%w: username is required", ErrInvalidInput)
	}
	if input.Email == "" {
		return fmt.Errorf("%w: email is required", ErrInvalidInput)
	}
	parsed, err := mail.ParseAddress(input.Email)
	if err != nil || parsed.Address != input.Email {
		return fmt.Errorf("%w: email must be a valid address", ErrInvalidInput)
	}
	if input.Age <= 0 {
		return fmt.Errorf("%w: age must be positive", ErrInvalidInput)
	}
	if len(input.Bio) > 500 || len(input.Phone) > 50 || len(input.JobTitle) > 100 {
		return fmt.Errorf("%w: bio must be 500 characters or less, phone 50, and job title 100", ErrInvalidInput)
	}
	if requirePassword && len(input.Password) < 8 {
		return fmt.Errorf("%w: password must be at least 8 characters", ErrInvalidInput)
	}
	if !requirePassword && input.Password != "" && len(input.Password) < 8 {
		return fmt.Errorf("%w: password must be at least 8 characters", ErrInvalidInput)
	}
	return nil
}

func hashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hashed), err
}

func toUser(entity *ent.User) User {
	username := ""
	if entity.Username != nil {
		username = *entity.Username
	}
	result := User{
		ID:        entity.ID,
		Name:      entity.Name,
		Username:  username,
		Email:     entity.Email,
		Age:       entity.Age,
		Bio:       entity.Bio,
		AvatarURL: entity.AvatarURL,
		Phone:     entity.Phone,
		JobTitle:  entity.JobTitle,
		Roles:     make([]Role, 0, len(entity.Edges.Roles)),
	}
	for _, role := range entity.Edges.Roles {
		result.Roles = append(result.Roles, Role{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
		})
	}
	return result
}
