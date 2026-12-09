package user

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

var ErrInvalidInput = errors.New("invalid user input")

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Hello(ctx context.Context) (string, error) {
	return s.repo.Hello(ctx)
}

func (s *Service) List(ctx context.Context, page pagination.Params) (pagination.Page[User], error) {
	entities, err := s.repo.List(ctx, page)
	if err != nil {
		return pagination.Page[User]{}, fmt.Errorf("list users: %w", err)
	}
	result := make([]User, 0, len(entities))
	for _, entity := range entities {
		result = append(result, toUser(entity))
	}
	return pagination.Build(result, page.Limit, func(user User) int { return user.ID }), nil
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
	entity, err := s.repo.Create(ctx, input.Name, input.Username, input.Email, input.Age, passwordHash)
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
	entity, err := s.repo.Update(ctx, id, input.Name, input.Username, input.Email, input.Age, passwordHash)
	if err != nil {
		return User{}, fmt.Errorf("update user %d: %w", id, err)
	}
	return toUser(entity), nil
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
		ID:       entity.ID,
		Name:     entity.Name,
		Username: username,
		Email:    entity.Email,
		Age:      entity.Age,
		Roles:    make([]Role, 0, len(entity.Edges.Roles)),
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
