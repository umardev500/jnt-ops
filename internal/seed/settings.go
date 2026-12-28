package seed

import (
	"context"
	"fmt"
	"strconv"

	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/ent/systemsetting"
	"github.com/umardev500/jnt-ops/internal/ent/user"
	"github.com/umardev500/jnt-ops/internal/module/settings"
)

// SeedSystemSettings creates missing system settings with their configured
// defaults and preserves values already changed by an administrator.
func SeedSystemSettings(ctx context.Context, client *ent.Client, singleSessionPerUser bool) error {
	developer, err := client.User.Query().Where(user.Username(developmentUsername)).Only(ctx)
	if err != nil {
		return fmt.Errorf("find development user for system settings seed: %w", err)
	}

	for _, definition := range settings.Catalog(singleSessionPerUser) {
		exists, err := client.SystemSetting.Query().Where(systemsetting.Key(definition.Key)).Exist(ctx)
		if err != nil {
			return fmt.Errorf("check seeded setting %q: %w", definition.Key, err)
		}
		if exists {
			continue
		}
		_, err = client.SystemSetting.Create().
			SetKey(definition.Key).
			SetValue(strconv.FormatBool(definition.DefaultValue)).
			SetUpdatedByID(developer.ID).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("seed setting %q: %w", definition.Key, err)
		}
	}
	return nil
}
