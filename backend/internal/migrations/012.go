package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration012 lets a staff account be confined to a single ocserv group.
// varchar(16) matches ocserv_users.group; '' means unrestricted.
var Migration012 = &gormigrate.Migration{
	ID: "012_add_user_allowed_group",
	Migrate: func(tx *gorm.DB) error {
		return tx.Exec(`
			ALTER TABLE users
				ADD COLUMN IF NOT EXISTS allowed_group VARCHAR(16) NOT NULL DEFAULT '';
		`).Error
	},
	Rollback: func(tx *gorm.DB) error {
		return tx.Exec(`
			ALTER TABLE users
				DROP COLUMN IF EXISTS allowed_group;
		`).Error
	},
}
