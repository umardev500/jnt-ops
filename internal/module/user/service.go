package user

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/umardev500/jnt-ops/internal/ent"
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

func (s *Service) List(ctx context.Context) ([]User, error) {
	entities, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	result := make([]User, 0, len(entities))
	for _, entity := range entities {
		result = append(result, toUser(entity))
	}
	return result, nil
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
	if err := validateUserInput(&input); err != nil {
		return User{}, err
	}
	entity, err := s.repo.Create(ctx, input.Name, input.Email, input.Age)
	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}
	return toUser(entity), nil
}

func (s *Service) Update(ctx context.Context, id int, input UserInput) (User, error) {
	if id <= 0 {
		return User{}, fmt.Errorf("%w: id must be a positive integer", ErrInvalidInput)
	}
	if err := validateUserInput(&input); err != nil {
		return User{}, err
	}
	entity, err := s.repo.Update(ctx, id, input.Name, input.Email, input.Age)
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

func validateUserInput(input *UserInput) error {
	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	if input.Name == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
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
	return nil
}

func toUser(entity *ent.User) User {
	result := User{
		ID:    entity.ID,
		Name:  entity.Name,
		Email: entity.Email,
		Age:   entity.Age,
		Roles: make([]Role, 0, len(entity.Edges.Roles)),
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
