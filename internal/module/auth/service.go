package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lestrrat-go/jwx/v4/jwa"
	"github.com/lestrrat-go/jwx/v4/jwt"
	"github.com/umardev500/jnt-ops/internal/config"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidToken = errors.New("invalid or expired access token")
var ErrInvalidCredentials = errors.New("username or password is incorrect")
var ErrInvalidLoginInput = errors.New("username and password are required")
var ErrSessionNotFound = errors.New("login session not found")

const emailClaim = "email"
const tokenUseClaim = "token_use"
const sessionIDClaim = "session_id"

type Claims struct {
	UserID    int
	Email     string
	SessionID string
}

type Service struct {
	repository    Repository
	permissions   PermissionChecker
	sessions      SessionStore
	sessionPolicy SessionPolicyProvider
	secret        []byte
	issuer        string
	tokenTTL      time.Duration
	refreshTTL    time.Duration
	now           func() time.Time
}

func NewService(repository Repository, permissions PermissionChecker, sessions SessionStore, sessionPolicy SessionPolicyProvider, cfg config.AuthConfig) *Service {
	return &Service{
		repository:    repository,
		permissions:   permissions,
		sessions:      sessions,
		sessionPolicy: sessionPolicy,
		secret:        []byte(cfg.JWTSecret),
		issuer:        cfg.JWTIssuer,
		tokenTTL:      cfg.TokenTTL,
		refreshTTL:    cfg.RefreshTokenTTL,
		now:           time.Now,
	}
}

func (s *Service) Login(ctx context.Context, username, password, ipAddress, userAgent string) (TokenResponse, error) {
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
	singleSessionPerUser, err := s.sessionPolicy.SingleSessionPerUser(ctx)
	if err != nil {
		return TokenResponse{}, fmt.Errorf("load login session policy: %w", err)
	}

	sessionID, err := newSessionID()
	if err != nil {
		return TokenResponse{}, fmt.Errorf("generate login session id: %w", err)
	}
	access, expiresAt, err := s.issueToken(ctx, credentials.ID, credentials.Email, sessionID, "access", s.tokenTTL)
	if err != nil {
		return TokenResponse{}, err
	}
	refresh, refreshExpiresAt, err := s.issueToken(ctx, credentials.ID, credentials.Email, sessionID, "refresh", s.refreshTTL)
	if err != nil {
		return TokenResponse{}, err
	}
	if err := s.repository.CreateSession(ctx, NewSession{
		SessionID: sessionID, UserID: credentials.ID, IPAddress: ipAddress,
		UserAgent: userAgent, ExpiresAt: refreshExpiresAt,
	}); err != nil {
		return TokenResponse{}, fmt.Errorf("record login session: %w", err)
	}
	if s.sessions.Enabled() {
		replacedSessions, err := s.sessions.Register(ctx, credentials.ID, sessionID, s.refreshTTL, singleSessionPerUser)
		if err != nil {
			_ = s.repository.EndSession(ctx, credentials.ID, sessionID, 0, "session_registry_failed")
			return TokenResponse{}, fmt.Errorf("register login session: %w", err)
		}
		for _, replacedID := range replacedSessions {
			if err := s.repository.EndSession(ctx, credentials.ID, replacedID, 0, "replaced_by_new_login"); err != nil && !errors.Is(err, ErrSessionNotFound) {
				_ = s.sessions.Revoke(ctx, credentials.ID, sessionID)
				_ = s.repository.EndSession(ctx, credentials.ID, sessionID, 0, "session_activation_failed")
				return TokenResponse{}, fmt.Errorf("close replaced login session: %w", err)
			}
		}
	}
	return TokenResponse{AccessToken: access, RefreshToken: refresh, SessionID: sessionID, TokenType: "Bearer", ExpiresAt: expiresAt}, nil
}

func (s *Service) Refresh(ctx context.Context, raw string) (TokenResponse, error) {
	claims, err := s.parseToken(raw, "refresh")
	if err != nil {
		return TokenResponse{}, ErrInvalidToken
	}
	if err := s.ValidateSession(ctx, claims); err != nil {
		return TokenResponse{}, err
	}
	refreshExpiresAt := s.now().UTC().Add(s.refreshTTL)
	if s.sessions.Enabled() {
		singleSessionPerUser, policyErr := s.sessionPolicy.SingleSessionPerUser(ctx)
		if policyErr != nil {
			return TokenResponse{}, fmt.Errorf("load refresh session policy: %w", policyErr)
		}
		replacedSessions, err := s.sessions.Register(ctx, claims.UserID, claims.SessionID, s.refreshTTL, singleSessionPerUser)
		if err != nil {
			return TokenResponse{}, fmt.Errorf("renew Redis login session: %w", err)
		}
		for _, replacedID := range replacedSessions {
			if err := s.repository.EndSession(ctx, claims.UserID, replacedID, 0, "replaced_by_new_login"); err != nil && !errors.Is(err, ErrSessionNotFound) {
				return TokenResponse{}, fmt.Errorf("close replaced login session: %w", err)
			}
		}
	}
	if err := s.repository.UpdateSessionExpiry(ctx, claims.UserID, claims.SessionID, refreshExpiresAt); err != nil {
		if errors.Is(err, ErrSessionNotFound) && s.sessions.Enabled() {
			_ = s.sessions.Revoke(ctx, claims.UserID, claims.SessionID)
		}
		return TokenResponse{}, fmt.Errorf("renew login session: %w", err)
	}
	access, expiresAt, err := s.issueToken(ctx, claims.UserID, claims.Email, claims.SessionID, "access", s.tokenTTL)
	if err != nil {
		return TokenResponse{}, err
	}
	refresh, _, err := s.issueToken(ctx, claims.UserID, claims.Email, claims.SessionID, "refresh", s.refreshTTL)
	if err != nil {
		return TokenResponse{}, err
	}
	return TokenResponse{AccessToken: access, RefreshToken: refresh, SessionID: claims.SessionID, TokenType: "Bearer", ExpiresAt: expiresAt}, nil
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

func (s *Service) ValidateSession(ctx context.Context, claims Claims) error {
	if claims.UserID <= 0 || claims.SessionID == "" {
		return ErrInvalidToken
	}
	active, err := s.sessions.IsActive(ctx, claims.UserID, claims.SessionID)
	if err != nil {
		return fmt.Errorf("check Redis login session: %w", err)
	}
	if !active {
		return ErrInvalidToken
	}
	return nil
}

func (s *Service) Logout(ctx context.Context, claims Claims) error {
	if err := s.ValidateSession(ctx, claims); err != nil {
		return err
	}
	if s.sessions.Enabled() {
		if err := s.sessions.Revoke(ctx, claims.UserID, claims.SessionID); err != nil {
			return fmt.Errorf("revoke Redis login session: %w", err)
		}
	}
	if err := s.repository.EndSession(ctx, claims.UserID, claims.SessionID, 0, "user_logout"); err != nil {
		return fmt.Errorf("record logout: %w", err)
	}
	return nil
}

func (s *Service) ListSessions(ctx context.Context, userID int, page pagination.Params, filters SessionFilters) (pagination.CursorPage[LoginSession], error) {
	if userID < 0 {
		return pagination.CursorPage[LoginSession]{}, fmt.Errorf("user id cannot be negative")
	}
	items, err := s.repository.ListSessions(ctx, userID, page, filters)
	if err != nil {
		return pagination.CursorPage[LoginSession]{}, fmt.Errorf("list login sessions: %w", err)
	}
	if s.sessions.Enabled() {
		for index := range items {
			active, err := s.sessions.IsActive(ctx, items[index].UserID, items[index].SessionID)
			if err != nil {
				return pagination.CursorPage[LoginSession]{}, fmt.Errorf("check Redis session state: %w", err)
			}
			items[index].Active = active
		}
	}
	return pagination.BuildCursor(items, page, func(item LoginSession) int { return item.ID }), nil
}

func (s *Service) ForceLogout(ctx context.Context, userID, actorID int, sessionID string) error {
	if userID <= 0 || actorID <= 0 || sessionID == "" {
		return fmt.Errorf("user, actor, and session ids are required")
	}
	if s.sessions.Enabled() {
		if err := s.sessions.Revoke(ctx, userID, sessionID); err != nil {
			return fmt.Errorf("revoke Redis login session: %w", err)
		}
	}
	if err := s.repository.EndSession(ctx, userID, sessionID, actorID, "admin_forced_logout"); err != nil {
		return fmt.Errorf("force logout user %d session: %w", userID, err)
	}
	return nil
}

func (s *Service) Close() error {
	return s.sessions.Close()
}

func (s *Service) issueToken(ctx context.Context, userID int, email, sessionID, tokenUse string, ttl time.Duration) (string, time.Time, error) {
	if err := ctx.Err(); err != nil {
		return "", time.Time{}, err
	}
	if userID <= 0 || email == "" || sessionID == "" {
		return "", time.Time{}, fmt.Errorf("user id, email, and session id are required")
	}
	now := s.now().UTC()
	expiresAt := now.Add(ttl)
	token, err := jwt.NewBuilder().
		Issuer(s.issuer).
		Subject(strconv.Itoa(userID)).
		IssuedAt(now).
		Expiration(expiresAt).
		Claim(emailClaim, email).
		Claim(sessionIDClaim, sessionID).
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
	sessionID, err := jwt.Get[string](token, sessionIDClaim)
	if err != nil || sessionID == "" {
		return Claims{}, ErrInvalidToken
	}
	use, err := jwt.Get[string](token, tokenUseClaim)
	if err != nil || use != expectedUse {
		return Claims{}, ErrInvalidToken
	}

	return Claims{UserID: userID, Email: email, SessionID: sessionID}, nil
}

func newSessionID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]), nil
}
