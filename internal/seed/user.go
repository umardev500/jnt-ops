package seed

import (
	"context"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/role"
	"github.com/umardev500/jnt-ops/internal/ent/user"
)

const (
	developmentUserName  = "Development User"
	developmentUsername  = "developer"
	developmentUserEmail = "developer@example.test"
	developmentUserAge   = 30
)

var developmentAccounts = []struct {
	name, username, email, roleName string
	bio, phone, jobTitle            string
}{
	{name: "Scanner Viewer", username: "scanner.viewer", email: "scanner.viewer@example.test", roleName: "scanner-viewer", bio: "Reviews scanner availability and usage.", phone: "+1-555-0201", jobTitle: "Operations Viewer"},
	{name: "Scanner Operator", username: "scanner.operator", email: "scanner.operator@example.test", roleName: "scanner-operator", bio: "Checks out scanners and coordinates maintenance.", phone: "+1-555-0202", jobTitle: "Scanner Operator"},
	{name: "User Manager", username: "user.manager", email: "user.manager@example.test", roleName: "user-manager", bio: "Maintains employee account details.", phone: "+1-555-0203", jobTitle: "User Administrator"},
}

// SeedDevelopmentUser creates a local user and assigns the seeded admin role.
// Existing user data and extra role assignments are preserved.
func SeedDevelopmentUser(ctx context.Context, client *ent.Client, password string) error {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash development user password: %w", err)
	}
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
			SetUsername(developmentUsername).
			SetEmail(developmentUserEmail).
			SetAge(developmentUserAge).
			SetBio("Coordinates scanner operations and manages the development environment.").
			SetPhone("+1-555-0100").
			SetJobTitle("Operations Administrator").
			SetPasswordHash(string(passwordHash)).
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
		if developmentUser.Username == nil || *developmentUser.Username == "" {
			if _, err := developmentUser.Update().SetUsername(developmentUsername).Save(ctx); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("set development user username: %w", err)
			}
		}
		if developmentUser.PasswordHash == "" {
			if _, err := developmentUser.Update().SetPasswordHash(string(passwordHash)).Save(ctx); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("set development user password: %w", err)
			}
		}
		profileUpdate := developmentUser.Update()
		profileChanged := false
		if developmentUser.Bio == "" {
			profileUpdate.SetBio("Coordinates scanner operations and manages the development environment.")
			profileChanged = true
		}
		if developmentUser.Phone == "" {
			profileUpdate.SetPhone("+1-555-0100")
			profileChanged = true
		}
		if developmentUser.JobTitle == "" {
			profileUpdate.SetJobTitle("Operations Administrator")
			profileChanged = true
		}
		if profileChanged {
			if _, err := profileUpdate.Save(ctx); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("populate development user profile: %w", err)
			}
		}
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

	for _, spec := range developmentAccounts {
		accountRole, err := tx.Client().Role.Query().Where(role.Name(spec.roleName)).Only(ctx)
		if err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("find role %q for development account: %w", spec.roleName, err)
		}
		account, err := tx.Client().User.Query().Where(user.Email(spec.email)).Only(ctx)
		if ent.IsNotFound(err) {
			_, err = tx.Client().User.Create().SetName(spec.name).SetUsername(spec.username).SetEmail(spec.email).
				SetAge(developmentUserAge).SetBio(spec.bio).SetPhone(spec.phone).SetJobTitle(spec.jobTitle).
				SetPasswordHash(string(passwordHash)).AddRoles(accountRole).Save(ctx)
			if err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("create development account %q: %w", spec.username, err)
			}
			continue
		}
		if err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("find development account %q: %w", spec.username, err)
		}
		if account.Username == nil || *account.Username == "" {
			if _, err := account.Update().SetUsername(spec.username).Save(ctx); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("set username for %q: %w", spec.username, err)
			}
		}
		if account.PasswordHash == "" {
			if _, err := account.Update().SetPasswordHash(string(passwordHash)).Save(ctx); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("set password for %q: %w", spec.username, err)
			}
		}
		profileUpdate := account.Update()
		profileChanged := false
		if account.Bio == "" {
			profileUpdate.SetBio(spec.bio)
			profileChanged = true
		}
		if account.Phone == "" {
			profileUpdate.SetPhone(spec.phone)
			profileChanged = true
		}
		if account.JobTitle == "" {
			profileUpdate.SetJobTitle(spec.jobTitle)
			profileChanged = true
		}
		if profileChanged {
			if _, err := profileUpdate.Save(ctx); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("populate profile for %q: %w", spec.username, err)
			}
		}
		roleIDs, err := account.QueryRoles().IDs(ctx)
		if err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("list roles for %q: %w", spec.username, err)
		}
		if !containsID(roleIDs, accountRole.ID) {
			if _, err := account.Update().AddRoles(accountRole).Save(ctx); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("assign role to %q: %w", spec.username, err)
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
