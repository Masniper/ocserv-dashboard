package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/mmtaee/ocserv-dashboard/common/pkg/logger"
	"gorm.io/gorm"
)

var Migration011 = &gormigrate.Migration{
	ID: "011_telegram_package_milli_price",

	Migrate: func(tx *gorm.DB) error {
		if err := tx.Exec(`
			ALTER TABLE telegram_packages
			ADD COLUMN IF NOT EXISTS milli_price_text VARCHAR(64) DEFAULT '';
		`).Error; err != nil {
			return err
		}
		logger.Info("migration 011 (telegram_packages milli_price_text) complete successfully")
		return nil
	},

	Rollback: func(tx *gorm.DB) error {
		return tx.Exec(`
			ALTER TABLE telegram_packages
			DROP COLUMN IF EXISTS milli_price_text;
		`).Error
	},
}
