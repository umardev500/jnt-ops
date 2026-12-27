package user

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"

	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

var ErrInvalidInput = errors.New("invalid user input")
var ErrInvalidCurrentPassword = errors.New("current password is incorrect")

const maxUserImportRows = 500

var userInputValidator = validator.New()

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
	users, err := s.repo.List(ctx, page, filters)
	if err != nil {
		return pagination.CursorPage[User]{}, fmt.Errorf("list users: %w", err)
	}
	return pagination.BuildCursor(users, page, func(user User) int { return user.ID }), nil
}

func (s *Service) Get(ctx context.Context, id int) (User, error) {
	if id <= 0 {
		return User{}, fmt.Errorf("%w: id must be a positive integer", ErrInvalidInput)
	}
	user, err := s.repo.Get(ctx, id)
	if err != nil {
		return User{}, fmt.Errorf("get user %d: %w", id, err)
	}
	return user, nil
}

func (s *Service) Create(ctx context.Context, input UserInput) (CreatedUser, error) {
	if err := validateCreateUserInput(&input); err != nil {
		return CreatedUser{}, err
	}
	if input.Name == "" {
		input.Name = input.Username
	}
	temporaryPassword, err := newTemporaryPassword()
	if err != nil {
		return CreatedUser{}, fmt.Errorf("generate temporary password: %w", err)
	}
	passwordHash, err := hashPassword(temporaryPassword)
	if err != nil {
		return CreatedUser{}, fmt.Errorf("hash user password: %w", err)
	}
	created, err := s.repo.Create(ctx, input.Name, input.Username, input.Email, input.Age, input.Bio, input.Phone, input.JobTitle, passwordHash, input.RoleIDs)
	if err != nil {
		return CreatedUser{}, fmt.Errorf("create user: %w", err)
	}
	return CreatedUser{User: created, TemporaryPassword: temporaryPassword}, nil
}

func (s *Service) Import(ctx context.Context, rows []UserCSVRow) (UserImportResult, error) {
	if len(rows) == 0 {
		return UserImportResult{}, fmt.Errorf("%w: CSV must contain at least one user row", ErrInvalidInput)
	}
	if len(rows) > maxUserImportRows {
		return UserImportResult{}, fmt.Errorf("%w: CSV cannot contain more than %d users", ErrInvalidInput, maxUserImportRows)
	}

	records := make([]UserImportRecord, 0, len(rows))
	temporaryPasswords := make(map[string]string, len(rows))
	for _, row := range rows {
		age, err := parseImportAge(row.Age)
		if err != nil {
			return UserImportResult{}, fmt.Errorf("%w: row %d: age must be a positive integer or blank", ErrInvalidInput, row.RowNumber)
		}
		input := UserInput{
			Name: row.Name, Username: row.Username, Email: row.Email, Phone: row.Phone,
			Age: age, Bio: row.Bio, JobTitle: row.JobTitle,
		}
		if err := validateUserFields(&input); err != nil {
			return UserImportResult{}, fmt.Errorf("%w: row %d: %v", ErrInvalidInput, row.RowNumber, err)
		}
		roleNames, err := parseImportRoleNames(row.RoleNames)
		if err != nil {
			return UserImportResult{}, fmt.Errorf("%w: row %d: %v", ErrInvalidInput, row.RowNumber, err)
		}
		if input.Name == "" {
			input.Name = input.Username
		}
		password, err := newTemporaryPassword()
		if err != nil {
			return UserImportResult{}, fmt.Errorf("generate temporary password for CSV row %d: %w", row.RowNumber, err)
		}
		passwordHash, err := hashPassword(password)
		if err != nil {
			return UserImportResult{}, fmt.Errorf("hash temporary password for CSV row %d: %w", row.RowNumber, err)
		}
		records = append(records, UserImportRecord{
			RowNumber: row.RowNumber,
			Name:      input.Name, Username: input.Username, Email: input.Email, Phone: input.Phone,
			RoleNames: roleNames, Age: input.Age, Bio: input.Bio, JobTitle: input.JobTitle,
			PasswordHash: passwordHash,
		})
		temporaryPasswords[input.Username] = password
	}

	batch, err := s.repo.Import(ctx, records)
	if err != nil {
		return UserImportResult{}, fmt.Errorf("import users from CSV: %w", err)
	}
	created := make([]CreatedUser, 0, len(batch.Users))
	for _, item := range batch.Users {
		created = append(created, CreatedUser{User: item, TemporaryPassword: temporaryPasswords[item.Username]})
	}
	return UserImportResult{
		Items: created, Skipped: batch.Skipped,
		Summary: UserImportSummary{
			TotalRows: len(rows), CreatedCount: len(created), SkippedCount: len(batch.Skipped),
		},
	}, nil
}

func parseImportAge(value string) (*int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	age, err := strconv.Atoi(value)
	if err != nil || age <= 0 {
		return nil, fmt.Errorf("invalid age")
	}
	return &age, nil
}

func parseImportRoleNames(value string) ([]string, error) {
	parts := strings.Split(value, "|")
	seen := make(map[string]struct{}, len(parts))
	roleNames := make([]string, 0, len(parts))
	for _, part := range parts {
		name := strings.ToLower(strings.TrimSpace(part))
		if name == "" {
			return nil, fmt.Errorf("role_names must contain one or more role names separated by |")
		}
		if _, exists := seen[name]; exists {
			return nil, fmt.Errorf("role_names cannot contain duplicate roles")
		}
		seen[name] = struct{}{}
		roleNames = append(roleNames, name)
	}
	return roleNames, nil
}

func newTemporaryPassword() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func (s *Service) ChangePassword(ctx context.Context, id int, input ChangePasswordInput) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	if err := userInputValidator.Struct(input); err != nil {
		return fmt.Errorf("%w: current_password and new_password must be at least 8 characters", ErrInvalidInput)
	}
	passwordHash, err := s.repo.GetPasswordHash(ctx, id)
	if err != nil {
		return fmt.Errorf("get user %d for password change: %w", id, err)
	}
	if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.CurrentPassword)) != nil {
		return ErrInvalidCurrentPassword
	}
	if input.CurrentPassword == input.NewPassword {
		return fmt.Errorf("%w: new password must differ from current password", ErrInvalidInput)
	}
	hash, err := hashPassword(input.NewPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}
	return s.repo.SetPasswordHash(ctx, id, hash)
}

func validateCreateUserInput(input *UserInput) error {
	if err := validateUserFields(input); err != nil {
		return err
	}
	if input.Password != "" {
		return fmt.Errorf("%w: password is generated for new accounts", ErrInvalidInput)
	}
	if len(input.RoleIDs) == 0 {
		return fmt.Errorf("%w: role_ids must contain at least one role", ErrInvalidInput)
	}
	seenRoleIDs := make(map[int]struct{}, len(input.RoleIDs))
	for _, roleID := range input.RoleIDs {
		if roleID <= 0 {
			return fmt.Errorf("%w: role_ids must contain positive integers", ErrInvalidInput)
		}
		if _, exists := seenRoleIDs[roleID]; exists {
			return fmt.Errorf("%w: role_ids cannot contain duplicates", ErrInvalidInput)
		}
		seenRoleIDs[roleID] = struct{}{}
	}
	return nil
}

func validateUserFields(input *UserInput) error {
	input.Name = strings.TrimSpace(input.Name)
	input.Username = strings.ToLower(strings.TrimSpace(input.Username))
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.Bio = strings.TrimSpace(input.Bio)
	input.Phone = strings.TrimSpace(input.Phone)
	input.JobTitle = strings.TrimSpace(input.JobTitle)
	err := userInputValidator.StructExcept(input, "RoleIDs")
	if err == nil {
		return nil
	}
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		fieldErr := validationErrors[0]
		field := strings.ToLower(fieldErr.Field())
		return fmt.Errorf("%w: %s is invalid (%s)", ErrInvalidInput, field, fieldErr.Tag())
	}
	return fmt.Errorf("%w: user fields are invalid", ErrInvalidInput)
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
	updated, err := s.repo.Update(ctx, id, input.Name, input.Username, input.Email, input.Age, input.Bio, input.Phone, input.JobTitle, passwordHash)
	if err != nil {
		return User{}, fmt.Errorf("update user %d: %w", id, err)
	}
	return updated, nil
}

func (s *Service) Patch(ctx context.Context, id int, input PatchInput) (User, error) {
	if id <= 0 {
		return User{}, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	if input.Name != nil {
		v := strings.TrimSpace(*input.Name)
		if v == "" || len(v) > 100 {
			return User{}, fmt.Errorf("%w: name is required and must be at most 100 characters", ErrInvalidInput)
		}
		input.Name = &v
	}
	if input.Username != nil {
		v := strings.ToLower(strings.TrimSpace(*input.Username))
		if len(v) < 3 || len(v) > 50 {
			return User{}, fmt.Errorf("%w: username must be 3 to 50 characters", ErrInvalidInput)
		}
		input.Username = &v
	}
	if input.Email != nil {
		v := strings.ToLower(strings.TrimSpace(*input.Email))
		parsed, err := mail.ParseAddress(v)
		if err != nil || parsed.Address != v {
			return User{}, fmt.Errorf("%w: email must be valid", ErrInvalidInput)
		}
		input.Email = &v
	}
	if input.Phone != nil {
		v := strings.TrimSpace(*input.Phone)
		if v == "" || len(v) > 50 {
			return User{}, fmt.Errorf("%w: phone is required and must be at most 50 characters", ErrInvalidInput)
		}
		input.Phone = &v
	}
	if input.JobTitle != nil {
		v := strings.TrimSpace(*input.JobTitle)
		if len(v) > 100 {
			return User{}, fmt.Errorf("%w: job_title must be at most 100 characters", ErrInvalidInput)
		}
		input.JobTitle = &v
	}
	if input.Bio != nil {
		v := strings.TrimSpace(*input.Bio)
		if len(v) > 500 {
			return User{}, fmt.Errorf("%w: bio must be at most 500 characters", ErrInvalidInput)
		}
		input.Bio = &v
	}
	if input.Age != nil && *input.Age <= 0 {
		return User{}, fmt.Errorf("%w: age must be positive", ErrInvalidInput)
	}
	current, err := s.repo.Get(ctx, id)
	if err != nil {
		return User{}, err
	}
	roleIDs := make(map[int]struct{}, len(current.Roles)+len(input.AddRoleIDs))
	for _, r := range current.Roles {
		roleIDs[r.ID] = struct{}{}
	}
	for _, r := range input.AddRoleIDs {
		roleIDs[r] = struct{}{}
	}
	for _, r := range input.RemoveRoleIDs {
		delete(roleIDs, r)
	}
	if len(roleIDs) == 0 {
		return User{}, fmt.Errorf("%w: user must retain at least one role", ErrInvalidInput)
	}
	updated, err := s.repo.Patch(ctx, id, input)
	if err != nil {
		return User{}, fmt.Errorf("patch user %d: %w", id, err)
	}
	return updated, nil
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
	updated, err := s.repo.UpdateProfile(ctx, id, input)
	if err != nil {
		return User{}, fmt.Errorf("update profile for user %d: %w", id, err)
	}
	return updated, nil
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
	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id, actorID int) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be a positive integer", ErrInvalidInput)
	}
	if actorID <= 0 {
		return fmt.Errorf("%w: actor id must be positive", ErrInvalidInput)
	}
	if err := s.repo.SoftDelete(ctx, id, actorID); err != nil {
		return fmt.Errorf("delete user %d: %w", id, err)
	}
	return nil
}

func (s *Service) HardDelete(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.HardDelete(ctx, id)
}

func (s *Service) Restore(ctx context.Context, id int) (User, error) {
	if id <= 0 {
		return User{}, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	user, err := s.repo.Restore(ctx, id)
	if err != nil {
		return User{}, fmt.Errorf("restore user %d: %w", id, err)
	}
	return user, nil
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
	if input.Age != nil && *input.Age <= 0 {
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
