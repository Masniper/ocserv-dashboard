package repository

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/mmtaee/ocserv-dashboard/backend/internal/models"
	"github.com/mmtaee/ocserv-dashboard/backend/internal/platform/database"
	"github.com/mmtaee/ocserv-dashboard/backend/pkg/request"
	"gorm.io/gorm"
)

const (
	activityRetention  = 90 * 24 * time.Hour
	activityPruneEvery = 100
)

type ActivityRepository struct {
	db      *gorm.DB
	inserts atomic.Uint64
}

func NewActivityRepository() *ActivityRepository {
	return &ActivityRepository{db: database.GetConnection()}
}

func (r *ActivityRepository) Create(ctx context.Context, activity *models.Activity) error {
	if err := r.db.WithContext(ctx).Create(activity).Error; err != nil {
		return err
	}
	// shortcut: prunes on every 100th insert per process (first insert included), so a quiet panel
	// keeps old rows longer; move to the worker's cron if retention must be exact.
	if r.inserts.Add(1)%activityPruneEvery == 1 {
		return r.db.WithContext(ctx).Where("created_at < ?", time.Now().Add(-activityRetention)).
			Delete(&models.Activity{}).Error
	}
	return nil
}

// List returns activities newest first, optionally for one staff account.
func (r *ActivityRepository) List(ctx context.Context, pagination *request.Pagination, userID uint) ([]models.Activity, int64, error) {
	byUser := func(db *gorm.DB) *gorm.DB {
		if userID != 0 {
			return db.Where("user_id = ?", userID)
		}
		return db
	}
	var total int64
	if err := r.db.WithContext(ctx).Model(&models.Activity{}).Scopes(byUser).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	pagination.Order, pagination.Sort = "id", "DESC"
	activities := []models.Activity{}
	err := request.Paginator(ctx, r.db, pagination).Scopes(byUser).Find(&activities).Error
	return activities, total, err
}
