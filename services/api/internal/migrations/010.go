package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/mmtaee/ocserv-dashboard/common/pkg/logger"
	"gorm.io/gorm"
)

var Migration010 = &gormigrate.Migration{
	ID: "010_telegram_payment_method_milli",

	Migrate: func(tx *gorm.DB) error {
		if err := tx.Exec(`
			ALTER TABLE telegram_settings
			ADD COLUMN IF NOT EXISTS milli_account VARCHAR(128) DEFAULT '',
			ADD COLUMN IF NOT EXISTS milli_holder VARCHAR(128) DEFAULT '',
			ADD COLUMN IF NOT EXISTS milli_tutorial_url VARCHAR(512) DEFAULT 'https://t.me/MasniperVpnChannel/25';
		`).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			ALTER TABLE telegram_requests
			ADD COLUMN IF NOT EXISTS payment_method VARCHAR(16) DEFAULT '';
		`).Error; err != nil {
			return err
		}
		logger.Info("migration 010 (telegram payment method + milli settings) complete successfully")
		return nil
	},

	Rollback: func(tx *gorm.DB) error {
		if err := tx.Exec(`
			ALTER TABLE telegram_settings
			DROP COLUMN IF EXISTS milli_account,
			DROP COLUMN IF EXISTS milli_holder,
			DROP COLUMN IF EXISTS milli_tutorial_url;
		`).Error; err != nil {
			return err
		}
		return tx.Exec(`
			ALTER TABLE telegram_requests
			DROP COLUMN IF EXISTS payment_method;
		`).Error
	},
}
