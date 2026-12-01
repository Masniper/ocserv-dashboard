package units

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/mmtaee/ocserv-dashboard/backend/internal/models"
	"github.com/mmtaee/ocserv-dashboard/backend/pkg/middlewares"
	"github.com/stretchr/testify/require"
)

type channelActivityStore chan models.Activity

func (s channelActivityStore) Create(_ context.Context, activity *models.Activity) error {
	s <- *activity
	return nil
}

func TestActivityRecorderRecordsOnlyAuthenticatedMutations(t *testing.T) {
	store := make(channelActivityStore, 10)
	auth := middlewares.AuthMiddleware(staticAuthenticator{})
	record := middlewares.ActivityRecorder(store)
	e := echo.New()
	g := e.Group("/api", func(next echo.HandlerFunc) echo.HandlerFunc { return auth(record(next)) })
	g.GET("/ocserv/users", func(c *echo.Context) error { return c.NoContent(http.StatusOK) })
	g.PATCH("/ocserv/users/:id", func(c *echo.Context) error { return c.NoContent(http.StatusOK) })
	// the real delete handler answers c.JSON(204, nil), which errors after the 204 is written
	g.DELETE("/ocserv/users/:id", func(c *echo.Context) error { return c.JSON(http.StatusNoContent, nil) })
	g.POST("/ocserv/users/:username/disconnect", func(c *echo.Context) error {
		return echo.NewHTTPError(http.StatusForbidden, "permission denied")
	})

	send := func(method, target, token string) int {
		req := httptest.NewRequest(method, target, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		response := httptest.NewRecorder()
		e.ServeHTTP(response, req)
		return response.Code
	}
	next := func() models.Activity {
		select {
		case activity := <-store:
			return activity
		case <-time.After(2 * time.Second):
			t.Fatal("activity was not recorded")
			return models.Activity{}
		}
	}

	// Skipped paths spawn nothing, so anything in the store afterwards came from a recorded call.
	require.Equal(t, http.StatusOK, send(http.MethodGet, "/api/ocserv/users", "normal"))
	require.Equal(t, http.StatusUnauthorized, send(http.MethodPatch, "/api/ocserv/users/42", ""))
	require.Equal(t, http.StatusUnauthorized, send(http.MethodPatch, "/api/ocserv/users/42", "bogus"))

	require.Equal(t, http.StatusOK, send(http.MethodPatch, "/api/ocserv/users/42?token=secret", "normal"))
	activity := next()
	require.NotNil(t, activity.UserID)
	require.Equal(t, uint(7), *activity.UserID)
	require.Equal(t, "staff", activity.Username)
	require.Equal(t, http.MethodPatch, activity.Method)
	require.Equal(t, "/api/ocserv/users/:id", activity.Path)
	require.Equal(t, "42", activity.Target)
	require.Equal(t, http.StatusOK, activity.Status)

	require.Equal(t, http.StatusForbidden, send(http.MethodPost, "/api/ocserv/users/team-a-alice/disconnect", "normal"))
	activity = next()
	require.Equal(t, "/api/ocserv/users/:username/disconnect", activity.Path)
	require.Equal(t, "team-a-alice", activity.Target)
	require.Equal(t, http.StatusForbidden, activity.Status)

	require.Equal(t, http.StatusNoContent, send(http.MethodDelete, "/api/ocserv/users/42", "normal"))
	require.Equal(t, http.StatusNoContent, next().Status)
	require.Empty(t, store)
}
