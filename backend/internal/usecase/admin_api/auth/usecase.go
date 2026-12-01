package auth

import (
	"context"

	"github.com/mmtaee/ocserv-dashboard/backend/internal/models"

	"github.com/mmtaee/ocserv-dashboard/backend/pkg/request"
)

type Usecase struct {
	repository Repository
	activities ActivityRepository
}

func New(repository Repository, activities ActivityRepository) *Usecase {
	return &Usecase{repository: repository, activities: activities}
}

func (u *Usecase) Logout(ctx context.Context, sessionID uint) error {
	return u.repository.DeleteByID(ctx, sessionID)
}

func (u *Usecase) Revoke(ctx context.Context, sessionID uint) error {
	return u.repository.DeleteByID(ctx, sessionID)
}

func (u *Usecase) Sessions(ctx context.Context, pagination *request.Pagination) ([]Session, int64, error) {
	stored, total, err := u.repository.List(ctx, pagination)
	if err != nil {
		return nil, 0, err
	}
	result := make([]Session, 0, len(stored))
	for _, session := range stored {
		result = append(result, Session{
			ID: session.ID, UserID: session.UserID, Username: session.User.Username,
			UserAgent: session.UserAgent, CreatedAt: session.CreatedAt, ExpireAt: session.ExpireAt,
		})
	}
	return result, total, nil
}

// Activities lists the staff audit log, newest first; userID 0 means every account.
func (u *Usecase) Activities(ctx context.Context, pagination *request.Pagination, userID uint) ([]models.Activity, int64, error) {
	return u.activities.List(ctx, pagination, userID)
}
