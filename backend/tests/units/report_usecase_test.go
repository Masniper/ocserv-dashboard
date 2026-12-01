package units

import (
	"context"
	"testing"
	"time"

	"github.com/mmtaee/ocserv-dashboard/backend/internal/models"
	"github.com/mmtaee/ocserv-dashboard/backend/internal/repository"
	reportusecase "github.com/mmtaee/ocserv-dashboard/backend/internal/usecase/admin_api/reports"
	"github.com/mmtaee/ocserv-dashboard/backend/pkg/request"
	"github.com/stretchr/testify/require"
)

type reportRepository struct {
	start *time.Time
	end   *time.Time
	group string
}

func (r *reportRepository) SessionLogs(_ context.Context, _ *request.Pagination, start, end *time.Time, group string) (*[]models.OcservUserSessionLog, int64, error) {
	r.group = group
	r.start, r.end = start, end
	logs := []models.OcservUserSessionLog{}
	return &logs, 0, nil
}

func (r *reportRepository) Statistics(context.Context, *time.Time, *time.Time, string) (*[]models.DailyTraffic, error) {
	result := []models.DailyTraffic{}
	return &result, nil
}

func (r *reportRepository) TotalBandwidthDateRange(context.Context, *time.Time, *time.Time, string) (repository.TotalBandwidths, error) {
	return repository.TotalBandwidths{}, nil
}

func (r *reportRepository) UsersStat(_ context.Context, group string) (repository.UserStatsResult, error) {
	r.group = group
	return repository.UserStatsResult{}, nil
}

func (r *reportRepository) TotalBandWidthUser(context.Context, uint) (repository.TotalBandwidths, error) {
	return repository.TotalBandwidths{}, nil
}

func (r *reportRepository) TenDaysStats(context.Context, string) ([]models.DailyTraffic, error) {
	return nil, nil
}

func (r *reportRepository) TotalUsers(context.Context, string) (int64, error) { return 0, nil }

func (r *reportRepository) TopBandwidthUser(context.Context, string) (repository.TopBandwidthUsers, error) {
	return repository.TopBandwidthUsers{}, nil
}

func (r *reportRepository) TotalBandwidth(context.Context, string) (repository.TotalBandwidths, error) {
	return repository.TotalBandwidths{}, nil
}

type reportSessions struct{}

func (reportSessions) OnlineSessions() ([]models.OnlineUserSession, error) {
	return []models.OnlineUserSession{
		{Username: "a1", Group: "team-a"}, {Username: "a1", Group: "team-a"},
		{Username: "a2", Group: "team-a"}, {Username: "b1", Group: "team-b"},
	}, nil
}

func TestReportUserReportScopesOnlineUsersToGroup(t *testing.T) {
	repo := &reportRepository{}
	usecase := reportusecase.New(repo, reportSessions{})

	scoped, err := usecase.UserReport(context.Background(), "team-a")
	require.NoError(t, err)
	require.Equal(t, 2, scoped.Online)
	require.Equal(t, "team-a", repo.group)

	all, err := usecase.UserReport(context.Background(), "")
	require.NoError(t, err)
	require.Equal(t, 3, all.Online)
	require.Equal(t, "", repo.group)
}

func TestReportSessionLogsNormalizesDateRangeInUsecase(t *testing.T) {
	repo := &reportRepository{}
	usecase := reportusecase.New(repo, reportSessions{})

	_, _, err := usecase.SessionLogs(
		context.Background(),
		&request.Pagination{Page: 1, PageSize: 10},
		reportusecase.SessionLogsData{DateStart: "2026-08-01", DateEnd: "2026-08-02"},
		"team-a",
	)

	require.NoError(t, err)
	require.Equal(t, time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), *repo.start)
	require.Equal(t, time.Date(2026, 8, 2, 23, 59, 59, 0, time.UTC), *repo.end)
	require.Equal(t, "team-a", repo.group)
}

func TestReportStatisticsRejectsInvalidRangeInUsecase(t *testing.T) {
	usecase := reportusecase.New(&reportRepository{}, reportSessions{})

	_, err := usecase.Statistics(context.Background(), reportusecase.StatisticsData{
		DateStart: "2026-08-03",
		DateEnd:   "2026-08-02",
	}, "")

	require.EqualError(t, err, "date start is after end")
}
