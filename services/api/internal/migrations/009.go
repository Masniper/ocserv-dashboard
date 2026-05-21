package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/mmtaee/ocserv-dashboard/common/pkg/logger"
	"gorm.io/gorm"
)

var Migration009 = &gormigrate.Migration{
	ID: "009_telegram_required_channel",

	Migrate: func(tx *gorm.DB) error {
		if err := tx.Exec(`
			ALTER TABLE telegram_settings
			ADD COLUMN IF NOT EXISTS required_channel_id BIGINT DEFAULT 0,
			ADD COLUMN IF NOT EXISTS required_channel_username VARCHAR(64) DEFAULT '';
		`).Error; err != nil {
			return err
		}
		logger.Info("migration 009 (telegram_settings required channel) complete successfully")
		return nil
	},

	Rollback: func(tx *gorm.DB) error {
		return tx.Exec(`
			ALTER TABLE telegram_settings
			DROP COLUMN IF EXISTS required_channel_id,
			DROP COLUMN IF EXISTS required_channel_username;
		`).Error
	},
}
