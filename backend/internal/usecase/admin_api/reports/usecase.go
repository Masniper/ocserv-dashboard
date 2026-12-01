package report

import (
	"context"
	"fmt"
	"slices"

	"github.com/mmtaee/ocserv-dashboard/backend/internal/models"
	"github.com/mmtaee/ocserv-dashboard/backend/internal/repository"
	"github.com/mmtaee/ocserv-dashboard/backend/pkg/request"
	"golang.org/x/sync/errgroup"
)

type Usecase struct {
	repository Repository
	sessions   SessionProvider
}

func New(repository Repository, sessions SessionProvider) *Usecase {
	return &Usecase{repository: repository, sessions: sessions}
}

func (u *Usecase) SessionLogs(ctx context.Context, pagination *request.Pagination, input SessionLogsData, group string) (*[]models.OcservUserSessionLog, int64, error) {
	start, end, err := parseDateRange(input.DateStart, input.DateEnd, false, false)
	if err != nil {
		return nil, 0, err
	}
	return u.repository.SessionLogs(ctx, pagination, start, end, group)
}

func (u *Usecase) Statistics(ctx context.Context, input StatisticsData, group string) (*[]models.DailyTraffic, error) {
	start, end, err := parseDateRange(input.DateStart, input.DateEnd, true, true)
	if err != nil {
		return nil, err
	}
	return u.repository.Statistics(ctx, start, end, group)
}

func (u *Usecase) TotalBandwidthDateRange(ctx context.Context, input TotalBandwidthData, group string) (repository.TotalBandwidths, error) {
	start, end, err := parseDateRange(input.DateStart, input.DateEnd, false, true)
	if err != nil {
		return repository.TotalBandwidths{}, err
	}
	return u.repository.TotalBandwidthDateRange(ctx, start, end, group)
}

func (u *Usecase) TotalBandWidthUser(ctx context.Context, id uint) (repository.TotalBandwidths, error) {
	return u.repository.TotalBandWidthUser(ctx, id)
}

func (u *Usecase) TenDaysStats(ctx context.Context, group string) ([]models.DailyTraffic, error) {
	return u.repository.TenDaysStats(ctx, group)
}

func (u *Usecase) TotalUsers(ctx context.Context, group string) (int64, error) {
	return u.repository.TotalUsers(ctx, group)
}

func (u *Usecase) TopBandwidthUser(ctx context.Context, group string) (repository.TopBandwidthUsers, error) {
	return u.repository.TopBandwidthUser(ctx, group)
}

func (u *Usecase) TotalBandwidth(ctx context.Context, group string) (repository.TotalBandwidths, error) {
	return u.repository.TotalBandwidth(ctx, group)
}

func (u *Usecase) UserReport(ctx context.Context, scope string) (*UserReport, error) {
	group, groupCtx := errgroup.WithContext(ctx)
	var onlineUsers []string
	var report UserReport

	group.Go(func() error {
		sessions, err := u.sessions.OnlineSessions()
		if err != nil {
			return fmt.Errorf("failed to get online users: %w", err)
		}
		for _, session := range InGroup(sessions, scope) {
			if !slices.Contains(onlineUsers, session.Username) {
				onlineUsers = append(onlineUsers, session.Username)
			}
		}
		return nil
	})
	group.Go(func() error {
		stats, err := u.repository.UsersStat(groupCtx, scope)
		if err != nil {
			return fmt.Errorf("failed to get users stats: %w", err)
		}
		report.Active = stats.Active
		report.Deactivated = stats.Deactivated
		report.Locked = stats.Locked
		return nil
	})
	if err := group.Wait(); err != nil {
		return nil, err
	}
	report.Online = len(onlineUsers)
	return &report, nil
}

// InGroup keeps the online sessions of one group; "" keeps all.
// shortcut: trusts ocserv's Groupname (the user's ocpasswd group), so a user moved to
// another group counts under the old one until it reconnects; fine for dashboard figures.
func InGroup(sessions []models.OnlineUserSession, group string) []models.OnlineUserSession {
	if group == "" {
		return sessions
	}
	kept := make([]models.OnlineUserSession, 0, len(sessions))
	for _, session := range sessions {
		if session.Group == group {
			kept = append(kept, session)
		}
	}
	return kept
}
