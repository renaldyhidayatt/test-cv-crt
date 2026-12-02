package middlewares

import (
	"errors"
	"hello/internal/domain"
	"net/http"

	"github.com/labstack/echo/v5"
	"go.uber.org/zap"
)

type Envelope struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Meta    any    `json:"meta,omitempty"`
}

func JSON(c *echo.Context, status int, message string, data any, meta any) error {
	return c.JSON(status, Envelope{Message: message, Data: data, Meta: meta})
}

func ErrorHandler(log *zap.Logger) echo.HTTPErrorHandler {
	return func(c *echo.Context, err error) {
		if resp, _ := echo.UnwrapResponse(c.Response()); resp != nil && resp.Committed {
			return
		}

		var appErr *domain.Error
		if errors.As(err, &appErr) {
			payload := map[string]any{"message": appErr.Message}
			if len(appErr.Fields) > 0 {
				payload["errors"] = appErr.Fields
			}
			_ = c.JSON(appErr.Status, payload)
			return
		}

		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			message := httpErr.Message
			if message == "" || message == http.StatusText(httpErr.Code) {
				message = http.StatusText(httpErr.Code)
			}
			_ = c.JSON(httpErr.Code, map[string]any{"message": message})
			return
		}

		if code := echo.StatusCode(err); code >= 400 && code < 500 {
			_ = c.JSON(code, map[string]any{"message": http.StatusText(code)})
			return
		}

		log.Error("unhandled error",
			zap.Error(err),
			zap.String("method", c.Request().Method),
			zap.String("path", c.Request().URL.Path),
			zap.String("request_id", c.Response().Header().Get(echo.HeaderXRequestID)),
		)
		_ = c.JSON(http.StatusInternalServerError, map[string]any{"message": "Internal server error"})
	}
}
