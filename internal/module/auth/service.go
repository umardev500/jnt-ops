package auth

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lestrrat-go/jwx/v4/jwa"
	"github.com/lestrrat-go/jwx/v4/jwt"
	"github.com/umardev500/jnt-ops/internal/config"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidToken = errors.New("invalid or expired access token")
var ErrInvalidCredentials = errors.New("username or password is incorrect")
var ErrInvalidLoginInput = errors.New("username and password are required")

const emailClaim = "email"
const tokenUseClaim = "token_use"

type Claims struct {
	UserID int
	Email  string
}

type Service struct {
	repository  Repository
	permissions PermissionChecker
	secret      []byte
	issuer      string
	tokenTTL    time.Duration
	now         func() time.Time
}

func NewService(repository Repository, permissions PermissionChecker, cfg config.AuthConfig) *Service {
	return &Service{
		repository:  repository,
		permissions: permissions,
		secret:      []byte(cfg.JWTSecret),
		issuer:      cfg.JWTIssuer,
		tokenTTL:    cfg.TokenTTL,
		now:         time.Now,
	}
}

func (s *Service) Login(ctx context.Context, username, password string) (TokenResponse, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if username == "" || password == "" {
		return TokenResponse{}, ErrInvalidLoginInput
	}

	credentials, err := s.repository.FindCredentialsByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return TokenResponse{}, ErrInvalidCredentials
		}
		return TokenResponse{}, fmt.Errorf("load login credentials: %w", err)
	}
	if credentials.PasswordHash == "" || bcrypt.CompareHashAndPassword([]byte(credentials.PasswordHash), []byte(password)) != nil {
		return TokenResponse{}, ErrInvalidCredentials
	}

	token, expiresAt, err := s.IssueAccessToken(ctx, credentials.ID, credentials.Email)
	if err != nil {
		return TokenResponse{}, err
	}
	refresh, _, err := s.issueToken(ctx, credentials.ID, credentials.Email, "refresh", 30*24*time.Hour)
	if err != nil {
		return TokenResponse{}, err
	}
	return TokenResponse{AccessToken: token, RefreshToken: refresh, TokenType: "Bearer", ExpiresAt: expiresAt}, nil
}

func (s *Service) Refresh(ctx context.Context, raw string) (TokenResponse, error) {
	claims, err := s.parseToken(raw, "refresh")
	if err != nil {
		return TokenResponse{}, ErrInvalidToken
	}
	access, expiresAt, err := s.IssueAccessToken(ctx, claims.UserID, claims.Email)
	if err != nil {
		return TokenResponse{}, err
	}
	refresh, _, err := s.issueToken(ctx, claims.UserID, claims.Email, "refresh", 30*24*time.Hour)
	if err != nil {
		return TokenResponse{}, err
	}
	return TokenResponse{AccessToken: access, RefreshToken: refresh, TokenType: "Bearer", ExpiresAt: expiresAt}, nil
}

func (s *Service) CurrentUser(ctx context.Context, userID int) (CurrentUserResponse, error) {
	if userID <= 0 {
		return CurrentUserResponse{}, fmt.Errorf("user id must be positive")
	}
	currentUser, err := s.repository.FindCurrentUser(ctx, userID)
	if err != nil {
		return CurrentUserResponse{}, fmt.Errorf("get current user: %w", err)
	}
	return currentUser, nil
}

func (s *Service) IssueAccessToken(ctx context.Context, userID int, email string) (string, time.Time, error) {
	if err := ctx.Err(); err != nil {
		return "", time.Time{}, err
	}
	if userID <= 0 || email == "" {
		return "", time.Time{}, fmt.Errorf("user id and email are required")
	}

	return s.issueToken(ctx, userID, email, "access", s.tokenTTL)
}

func (s *Service) issueToken(ctx context.Context, userID int, email, tokenUse string, ttl time.Duration) (string, time.Time, error) {
	if err := ctx.Err(); err != nil {
		return "", time.Time{}, err
	}
	now := s.now().UTC()
	expiresAt := now.Add(ttl)
	token, err := jwt.NewBuilder().
		Issuer(s.issuer).
		Subject(strconv.Itoa(userID)).
		IssuedAt(now).
		Expiration(expiresAt).
		Claim(emailClaim, email).
		Claim(tokenUseClaim, tokenUse).
		Build()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("build access token: %w", err)
	}

	signed, err := jwt.Sign(token, jwt.WithKey(jwa.HS256(), s.secret))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign access token: %w", err)
	}
	return string(signed), expiresAt, nil
}

func (s *Service) ParseAccessToken(raw string) (Claims, error) {
	return s.parseToken(raw, "access")
}

func (s *Service) parseToken(raw, expectedUse string) (Claims, error) {
	token, err := jwt.Parse([]byte(raw),
		jwt.WithKey(jwa.HS256(), s.secret),
		jwt.WithIssuer(s.issuer),
	)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}

	subject, ok := token.Subject()
	if !ok {
		return Claims{}, ErrInvalidToken
	}
	userID, err := strconv.Atoi(subject)
	if err != nil || userID <= 0 {
		return Claims{}, ErrInvalidToken
	}
	email, err := jwt.Get[string](token, emailClaim)
	if err != nil || email == "" {
		return Claims{}, ErrInvalidToken
	}
	use, err := jwt.Get[string](token, tokenUseClaim)
	if err != nil || use != expectedUse {
		return Claims{}, ErrInvalidToken
	}

	return Claims{UserID: userID, Email: email}, nil
}
