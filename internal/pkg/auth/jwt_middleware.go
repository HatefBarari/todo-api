package auth

import (
	"net/http"
	"strings"

	"github.com/HatefBarari/todo-api/config"
	"github.com/HatefBarari/todo-api/internal/pkg/httputil"
	"github.com/labstack/echo/v4"
)

// Middleware بررسی Bearer توکن
func Middleware(cfg *config.Config) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, httputil.NewError(401, "missing token"))
			}
			bearer := strings.Split(authHeader, " ")
			if len(bearer) != 2 || bearer[0] != "Bearer" {
				return c.JSON(http.StatusUnauthorized, httputil.NewError(401, "invalid token format"))
			}
			claims, err := ValidateToken(bearer[1], cfg.Auth.AccessSecret)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, httputil.NewError(401, "invalid or expired token"))
			}
			// ذخیره userID در context
			c.Set("userID", claims.UserID)
			return next(c)
		}
	}
}