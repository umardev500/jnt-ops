package seed

import (
	"context"
	"fmt"

	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/role"
	"github.com/umardev500/jnt-ops/internal/ent/user"
)

const (
	developmentUserName  = "Development User"
	developmentUserEmail = "developer@example.test"
	developmentUserAge   = 30
)

// SeedDevelopmentUser creates a local user and assigns the seeded admin role.
// Existing user data and extra role assignments are preserved.
func SeedDevelopmentUser(ctx context.Context, client *ent.Client) error {
	tx, err := client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin development user seed transaction: %w", err)
	}

	admin, err := tx.Client().Role.Query().Where(role.Name(adminRoleName)).Only(ctx)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("find seeded admin role: %w", err)
	}

	developmentUser, err := tx.Client().User.Query().Where(user.Email(developmentUserEmail)).Only(ctx)
	if ent.IsNotFound(err) {
		developmentUser, err = tx.Client().User.Create().
			SetName(developmentUserName).
			SetEmail(developmentUserEmail).
			SetAge(developmentUserAge).
			AddRoles(admin).
			Save(ctx)
		if err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("create development user: %w", err)
		}
	} else if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("find development user: %w", err)
	} else {
		roleIDs, err := developmentUser.QueryRoles().IDs(ctx)
		if err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("list development user roles: %w", err)
		}
		if !containsID(roleIDs, admin.ID) {
			if _, err := developmentUser.Update().AddRoles(admin).Save(ctx); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("assign admin role to development user: %w", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit development user seed transaction: %w", err)
	}
	return nil
}

func containsID(ids []int, target int) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}
