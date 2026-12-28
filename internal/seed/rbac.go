package seed

import (
	"context"
	"fmt"

	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/feature"
	"github.com/umardev500/jnt-ops/internal/ent/permission"
	"github.com/umardev500/jnt-ops/internal/ent/role"
)

type permissionSeed struct {
	name        string
	description string
}

type featureSeed struct {
	name        string
	description string
	permissions []permissionSeed
}

var rbacCatalog = []featureSeed{
	{
		name:        "users",
		description: "Manage user accounts",
		permissions: []permissionSeed{
			{name: "read", description: "View users"},
			{name: "create", description: "Create users"},
			{name: "update", description: "Update users"},
			{name: "delete", description: "Delete users"},
			{name: "hard_delete", description: "Permanently delete user accounts"},
			{name: "manage_sessions", description: "View and revoke user login sessions"},
		},
	},
	{
		name:        "auth",
		description: "Manage authentication and login sessions",
		permissions: []permissionSeed{
			{name: "manage", description: "View and update authentication settings"},
		},
	},
	{
		name:        "rbac",
		description: "Manage roles and permissions",
		permissions: []permissionSeed{
			{name: "manage", description: "Manage roles, permissions, and assignments"},
			{name: "hard_delete", description: "Permanently delete roles"},
		},
	},
	{
		name:        "scanners",
		description: "Track company scanner devices and usage",
		permissions: []permissionSeed{
			{name: "read", description: "View scanners and usage history"},
			{name: "create", description: "Register scanners"},
			{name: "update", description: "Update scanner details and status"},
			{name: "delete", description: "Remove unused scanners"},
			{name: "hard_delete", description: "Permanently remove scanner records"},
			{name: "checkout", description: "Check out scanners"},
			{name: "return", description: "Return scanners"},
			{name: "maintenance", description: "Report and manage scanner repairs"},
		},
	},
	{
		name:        "dashboard",
		description: "View dashboard summaries",
		permissions: []permissionSeed{
			{name: "read", description: "View the dashboard overview"},
		},
	},
	{
		name:        "settings",
		description: "Manage system-wide application settings",
		permissions: []permissionSeed{
			{name: "manage", description: "View and update system settings"},
		},
	},
	{
		name:        "audit",
		description: "Review system audit events",
		permissions: []permissionSeed{
			{name: "read", description: "View audit logs"},
		},
	},
}

const adminRoleName = "admin"

var developmentRoles = []struct {
	name, description, feature string
	permissions                []string
}{
	{name: "scanner-viewer", description: "Read-only scanner access", feature: "scanners", permissions: []string{"read"}},
	{name: "scanner-operator", description: "Scanner checkout, return, and maintenance access", feature: "scanners", permissions: []string{"read", "checkout", "return", "maintenance"}},
	{name: "user-manager", description: "User account read and update access", feature: "users", permissions: []string{"read", "update"}},
}

// SeedRBAC creates or updates the application-managed RBAC catalog and ensures
// the admin role has every permission in that catalog. Existing extra role
// permissions are preserved.
func SeedRBAC(ctx context.Context, client *ent.Client) error {
	tx, err := client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin RBAC seed transaction: %w", err)
	}

	if err := seedRBAC(ctx, tx.Client()); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("seed RBAC catalog: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit RBAC seed transaction: %w", err)
	}
	return nil
}

func seedRBAC(ctx context.Context, client *ent.Client) error {
	var permissions []*ent.Permission
	for _, featureSpec := range rbacCatalog {
		featureEntity, err := ensureFeature(ctx, client, featureSpec.name, featureSpec.description)
		if err != nil {
			return err
		}

		for _, permissionSpec := range featureSpec.permissions {
			permissionEntity, err := ensurePermission(ctx, client, featureEntity, permissionSpec)
			if err != nil {
				return err
			}
			permissions = append(permissions, permissionEntity)
		}
	}

	admin, err := ensureRole(ctx, client, adminRoleName, "Administrator role")
	if err != nil {
		return err
	}

	assignedIDs, err := admin.QueryPermissions().IDs(ctx)
	if err != nil {
		return fmt.Errorf("list admin permissions: %w", err)
	}
	assigned := make(map[int]struct{}, len(assignedIDs))
	for _, id := range assignedIDs {
		assigned[id] = struct{}{}
	}

	var missing []*ent.Permission
	for _, permissionEntity := range permissions {
		if _, ok := assigned[permissionEntity.ID]; !ok {
			missing = append(missing, permissionEntity)
		}
	}
	if len(missing) > 0 {
		if _, err := admin.Update().AddPermissions(missing...).Save(ctx); err != nil {
			return fmt.Errorf("assign permissions to admin role: %w", err)
		}
	}

	for _, spec := range developmentRoles {
		seededRole, err := ensureRole(ctx, client, spec.name, spec.description)
		if err != nil {
			return err
		}
		for _, permissionName := range spec.permissions {
			permissionEntity, err := client.Permission.Query().Where(
				permission.Name(permissionName),
				permission.HasFeatureWith(feature.Name(spec.feature)),
			).Only(ctx)
			if err != nil {
				return fmt.Errorf("find permission %s.%s: %w", spec.feature, permissionName, err)
			}
			assigned, err := seededRole.QueryPermissions().Where(permission.ID(permissionEntity.ID)).Exist(ctx)
			if err != nil {
				return fmt.Errorf("check permission %s.%s on role %s: %w", spec.feature, permissionName, spec.name, err)
			}
			if !assigned {
				if _, err := seededRole.Update().AddPermissions(permissionEntity).Save(ctx); err != nil {
					return fmt.Errorf("assign permission %s.%s to role %s: %w", spec.feature, permissionName, spec.name, err)
				}
			}
		}
	}

	return nil
}

func ensureFeature(ctx context.Context, client *ent.Client, name, description string) (*ent.Feature, error) {
	entity, err := client.Feature.Query().Where(feature.Name(name)).Only(ctx)
	if err == nil {
		if entity.Description != description {
			entity, err = client.Feature.UpdateOneID(entity.ID).SetDescription(description).Save(ctx)
		}
		return entity, err
	}
	if !ent.IsNotFound(err) {
		return nil, fmt.Errorf("find feature %q: %w", name, err)
	}

	entity, err = client.Feature.Create().SetName(name).SetDescription(description).Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create feature %q: %w", name, err)
	}
	return entity, nil
}

func ensurePermission(ctx context.Context, client *ent.Client, featureEntity *ent.Feature, spec permissionSeed) (*ent.Permission, error) {
	entity, err := client.Permission.Query().
		Where(
			permission.Name(spec.name),
			permission.HasFeatureWith(feature.ID(featureEntity.ID)),
		).
		Only(ctx)
	if err == nil {
		if entity.Description != spec.description {
			entity, err = client.Permission.UpdateOneID(entity.ID).SetDescription(spec.description).Save(ctx)
		}
		return entity, err
	}
	if !ent.IsNotFound(err) {
		return nil, fmt.Errorf("find permission %q for feature %q: %w", spec.name, featureEntity.Name, err)
	}

	entity, err = client.Permission.Create().
		SetName(spec.name).
		SetDescription(spec.description).
		SetFeature(featureEntity).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create permission %q for feature %q: %w", spec.name, featureEntity.Name, err)
	}
	return entity, nil
}

func ensureRole(ctx context.Context, client *ent.Client, name, description string) (*ent.Role, error) {
	entity, err := client.Role.Query().Where(role.Name(name)).Only(ctx)
	if err == nil {
		if entity.Description != description {
			entity, err = client.Role.UpdateOneID(entity.ID).SetDescription(description).Save(ctx)
		}
		return entity, err
	}
	if !ent.IsNotFound(err) {
		return nil, fmt.Errorf("find role %q: %w", name, err)
	}

	entity, err = client.Role.Create().SetName(name).SetDescription(description).Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create role %q: %w", name, err)
	}
	return entity, nil
}
