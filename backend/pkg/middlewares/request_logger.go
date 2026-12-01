package middlewares

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/mmtaee/ocserv-dashboard/backend/internal/platform/logging"
)

func RequestLoggerMiddleware(service string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			start := time.Now()

			err := next(c)

			req := c.Request()
			status := responseStatus(c, err)
			path := c.Path()
			if path == "" {
				path = req.URL.Path
			}
			logger.Request(service, c.RealIP(), fmt.Sprintf("%s %s", req.Method, path), status, time.Since(start))

			return err
		}
	}
}

// responseStatus is the status the client gets, including errors the handler returned unwritten.
func responseStatus(c *echo.Context, err error) int {
	status := http.StatusOK
	if echoResponse, unwrapErr := echo.UnwrapResponse(c.Response()); unwrapErr == nil {
		status = echoResponse.Status
		// headers already went out (e.g. c.JSON(204, nil) errors on the body after writing 204):
		// the written status is what the client got
		if echoResponse.Committed {
			return status
		}
	}
	if err != nil && status < http.StatusBadRequest {
		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			status = httpErr.Code
		} else {
			status = http.StatusInternalServerError
		}
	}
	return status
}
