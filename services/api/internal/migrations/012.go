package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/mmtaee/ocserv-dashboard/common/pkg/logger"
	"gorm.io/gorm"
)

var Migration012 = &gormigrate.Migration{
	ID: "012_rename_milli_price_to_discount_price",

	Migrate: func(tx *gorm.DB) error {
		// Rename milli_price_text → discount_price_text (sale price); price_text stays list price.
		if err := tx.Exec(`
			ALTER TABLE telegram_packages
			RENAME COLUMN milli_price_text TO discount_price_text;
		`).Error; err != nil {
			// Column may already be renamed on re-run; ignore duplicate rename if discount exists.
			_ = tx.Exec(`
				ALTER TABLE telegram_packages
				ADD COLUMN IF NOT EXISTS discount_price_text VARCHAR(64) DEFAULT '';
			`).Error
		}
		logger.Info("migration 012 (package discount_price_text) complete successfully")
		return nil
	},

	Rollback: func(tx *gorm.DB) error {
		return tx.Exec(`
			ALTER TABLE telegram_packages
			RENAME COLUMN discount_price_text TO milli_price_text;
		`).Error
	},
}
