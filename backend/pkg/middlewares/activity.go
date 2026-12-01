package middlewares

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/mmtaee/ocserv-dashboard/backend/internal/models"
	"github.com/mmtaee/ocserv-dashboard/backend/internal/platform/logging"
)

type ActivityStore interface {
	Create(ctx context.Context, activity *models.Activity) error
}

// ActivityRecorder audits mutating admin calls. Chain it right after AuthMiddleware so the
// principal is set; unauthenticated calls never reach it. Only the route pattern and a path
// parameter are stored: never bodies, query strings or headers.
func ActivityRecorder(store ActivityStore) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			err := next(c)
			activity, ok := activityFor(c, err)
			if ok {
				// Recorded off the request path so a slow or failing insert never reaches the client.
				go func() {
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()
					if storeErr := store.Create(ctx, &activity); storeErr != nil {
						logger.Error("record activity %s %s: %v", activity.Method, activity.Path, storeErr)
					}
				}()
			}
			return err
		}
	}
}

func activityFor(c *echo.Context, err error) (models.Activity, bool) {
	method := c.Request().Method
	if method != http.MethodPost && method != http.MethodPut && method != http.MethodPatch && method != http.MethodDelete {
		return models.Activity{}, false
	}
	principal, principalErr := Principal(c)
	if principalErr != nil {
		return models.Activity{}, false
	}
	target := c.Param("username")
	if target == "" {
		target = c.Param("id")
	}
	userID := principal.UserID
	return models.Activity{
		UserID: &userID, Username: principal.Username, Method: method, Path: c.Path(),
		Target: truncate(target, 64), Status: responseStatus(c, err), IP: truncate(c.RealIP(), 64),
	}, true
}

func truncate(value string, limit int) string {
	if len(value) > limit {
		return value[:limit]
	}
	return value
}
