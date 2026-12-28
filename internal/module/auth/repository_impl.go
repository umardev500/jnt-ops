package auth

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/authsession"
	"github.com/umardev500/jnt-ops/internal/ent/feature"
	"github.com/umardev500/jnt-ops/internal/ent/permission"
	"github.com/umardev500/jnt-ops/internal/ent/role"
	"github.com/umardev500/jnt-ops/internal/ent/user"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

var ErrUserNotFound = errors.New("user not found")

type entRepository struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) Repository {
	return &entRepository{client: client}
}

func (r *entRepository) FindCredentialsByUsername(ctx context.Context, username string) (UserCredentials, error) {
	entity, err := r.client.User.Query().Where(user.Username(username), user.DeletedAtIsNil()).Only(ctx)
	if ent.IsNotFound(err) {
		return UserCredentials{}, ErrUserNotFound
	}
	if err != nil {
		return UserCredentials{}, fmt.Errorf("find user credentials by username: %w", err)
	}
	return UserCredentials{ID: entity.ID, Email: entity.Email, Username: username, PasswordHash: entity.PasswordHash}, nil
}

func (r *entRepository) CreateSession(ctx context.Context, input NewSession) error {
	create := r.client.AuthSession.Create().
		SetSessionKey(input.SessionID).
		SetUserID(input.UserID).
		SetExpiresAt(input.ExpiresAt)
	if input.IPAddress != "" {
		create.SetIPAddress(input.IPAddress)
	}
	if input.UserAgent != "" {
		create.SetUserAgent(input.UserAgent)
	}
	if _, err := create.Save(ctx); err != nil {
		return fmt.Errorf("create login session: %w", err)
	}
	return nil
}

func (r *entRepository) IsSessionActive(ctx context.Context, userID int, sessionID string) (bool, error) {
	active, err := r.client.AuthSession.Query().Where(
		authsession.SessionKey(sessionID),
		authsession.HasUserWith(user.ID(userID), user.DeletedAtIsNil()),
		authsession.LoggedOutAtIsNil(),
		authsession.ExpiresAtGT(time.Now().UTC()),
	).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("check active login session: %w", err)
	}
	return active, nil
}

func (r *entRepository) UpdateSessionExpiry(ctx context.Context, userID int, sessionID string, expiresAt time.Time) error {
	if _, err := r.client.AuthSession.Update().Where(
		authsession.SessionKey(sessionID),
		authsession.HasUserWith(user.ID(userID)),
		authsession.LoggedOutAtIsNil(),
	).SetExpiresAt(expiresAt).Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return ErrSessionNotFound
		}
		return fmt.Errorf("extend login session: %w", err)
	}
	return nil
}

func (r *entRepository) EndSession(ctx context.Context, userID int, sessionID string, actorID int, reason string) error {
	update := r.client.AuthSession.Update().Where(
		authsession.SessionKey(sessionID),
		authsession.HasUserWith(user.ID(userID)),
		authsession.LoggedOutAtIsNil(),
	).SetLoggedOutAt(time.Now().UTC()).SetLogoutReason(reason)
	if actorID > 0 {
		update.SetLoggedOutByID(actorID)
	}
	if _, err := update.Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return ErrSessionNotFound
		}
		return fmt.Errorf("end login session: %w", err)
	}
	return nil
}

func (r *entRepository) ListSessions(ctx context.Context, userID int, page pagination.Params, filters SessionFilters) ([]LoginSession, error) {
	query := r.client.AuthSession.Query()
	if userID > 0 {
		query.Where(authsession.HasUserWith(user.ID(userID)))
	}
	if filters.Query != "" {
		query.Where(authsession.HasUserWith(user.Or(
			user.NameContainsFold(filters.Query),
			user.UsernameContainsFold(filters.Query),
			user.EmailContainsFold(filters.Query),
			user.PhoneContainsFold(filters.Query),
			user.JobTitleContainsFold(filters.Query),
		)))
	}
	if filters.Active != nil {
		now := time.Now().UTC()
		if *filters.Active {
			query.Where(authsession.LoggedOutAtIsNil(), authsession.ExpiresAtGT(now))
		} else {
			query.Where(authsession.Or(authsession.LoggedOutAtNotNil(), authsession.ExpiresAtLTE(now)))
		}
	}
	if page.BeforeID > 0 {
		query.Where(authsession.IDLT(page.BeforeID))
	}
	if page.AfterID > 0 {
		query.Where(authsession.IDGT(page.AfterID))
	}
	order := authsession.ByID(sql.OrderDesc())
	if page.Backward {
		order = authsession.ByID(sql.OrderAsc())
	}
	entities, err := query.WithUser().WithLoggedOutBy().Order(order).Limit(page.Limit + 1).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list login sessions for user %d: %w", userID, err)
	}
	now := time.Now().UTC()
	sessions := make([]LoginSession, 0, len(entities))
	for _, entity := range entities {
		item := LoginSession{
			ID: entity.ID, SessionID: entity.SessionKey, UserID: userID,
			IPAddress: entity.IPAddress, UserAgent: entity.UserAgent, LoggedInAt: entity.LoggedInAt,
			ExpiresAt: entity.ExpiresAt, LoggedOutAt: entity.LoggedOutAt,
			LoggedOutByID: entity.LoggedOutByID, LogoutReason: entity.LogoutReason,
			Active: entity.LoggedOutAt == nil && entity.ExpiresAt.After(now),
		}
		if sessionUser, err := entity.Edges.UserOrErr(); err == nil {
			item.UserID = sessionUser.ID
			item.User = SessionUserSummary{ID: sessionUser.ID, Name: sessionUser.Name, Username: sessionUser.Username}
		}
		if loggedOutBy, err := entity.Edges.LoggedOutByOrErr(); err == nil {
			item.LoggedOutBy = &SessionUserSummary{ID: loggedOutBy.ID, Name: loggedOutBy.Name, Username: loggedOutBy.Username}
		}
		sessions = append(sessions, item)
	}
	return sessions, nil
}

func (r *entRepository) FindCurrentUser(ctx context.Context, id int) (CurrentUserResponse, error) {
	entity, err := r.client.User.Query().
		Where(user.ID(id), user.DeletedAtIsNil()).
		WithRoles(func(roleQuery *ent.RoleQuery) {
			roleQuery.Where(role.DeletedAtIsNil()).Order(role.ByID(sql.OrderAsc())).
				WithPermissions(func(permissionQuery *ent.PermissionQuery) {
					permissionQuery.Order(permission.ByID(sql.OrderAsc())).
						WithFeature(func(featureQuery *ent.FeatureQuery) {
							featureQuery.Where(feature.Enabled(true))
						})
				})
		}).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return CurrentUserResponse{}, ErrUserNotFound
		}
		return CurrentUserResponse{}, fmt.Errorf("find current user %d: %w", id, err)
	}

	result := CurrentUserResponse{
		User: CurrentUser{
			ID:        entity.ID,
			Name:      entity.Name,
			Username:  entity.Username,
			Email:     entity.Email,
			AvatarURL: entity.AvatarURL,
			Bio:       entity.Bio,
			Phone:     entity.Phone,
			JobTitle:  entity.JobTitle,
		},
		Roles:       make([]RoleSummary, 0, len(entity.Edges.Roles)),
		Permissions: make([]string, 0),
	}
	permissionSet := make(map[string]struct{})
	for _, assignedRole := range entity.Edges.Roles {
		result.Roles = append(result.Roles, RoleSummary{ID: assignedRole.ID, Name: assignedRole.Name})
		for _, granted := range assignedRole.Edges.Permissions {
			activeFeature, err := granted.Edges.FeatureOrErr()
			if err != nil {
				continue
			}
			key := activeFeature.Name + "." + granted.Name
			permissionSet[key] = struct{}{}
		}
	}
	for key := range permissionSet {
		result.Permissions = append(result.Permissions, key)
	}
	sort.Strings(result.Permissions)
	return result, nil
}
