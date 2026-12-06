package internal

import (
	"online-store-api/internal/models"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	JWT_Realm           string        = "online-store-api"
	JWT_Access_Timeout  time.Duration = time.Minute * 15
	JWT_Refresh_Timeout time.Duration = time.Hour * 3
)

func authorizator() func(c *gin.Context, data any) bool {
	return func(c *gin.Context, data any) bool {
		user, ok := data.(*models.User)
		if !ok {
			return false
		}

		path := c.Request.URL.Path

		Logger().Debug("authorization check!", "user", user.Username, "role", user.Role, "path", path, "method", c.Request.Method)

		/* TODO: do something more fancy for authentication */
		if user.Role == models.ADMIN {
			return true
		}

		if strings.HasPrefix(path, "/admin/") {
			return user.Role == models.ADMIN
		}

		/* all auth and user paths MUST be accessible by everyone! */
		if strings.HasPrefix(path, "/user/") || strings.HasPrefix(path, "/auth/") {
			return true
		}

		// default: deny access
		return false
	}
}
