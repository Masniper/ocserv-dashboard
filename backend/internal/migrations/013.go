package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration013 adds the staff activity audit log. user_id is nulled when the
// account is deleted; username keeps who it was.
var Migration013 = &gormigrate.Migration{
	ID: "013_create_activities",
	Migrate: func(tx *gorm.DB) error {
		return tx.Exec(`
			CREATE TABLE IF NOT EXISTS activities (
				id BIGSERIAL PRIMARY KEY,
				user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
				username VARCHAR(16) NOT NULL,
				method VARCHAR(8) NOT NULL,
				path VARCHAR(255) NOT NULL,
				target VARCHAR(64) NOT NULL DEFAULT '',
				status INTEGER NOT NULL,
				ip VARCHAR(64) NOT NULL DEFAULT '',
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);
			CREATE INDEX IF NOT EXISTS idx_activities_created_at ON activities (created_at);
			CREATE INDEX IF NOT EXISTS idx_activities_user_id ON activities (user_id);
		`).Error
	},
	Rollback: func(tx *gorm.DB) error {
		return tx.Exec(`DROP TABLE IF EXISTS activities;`).Error
	},
}
