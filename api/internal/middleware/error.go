package middleware

import (
	"online-store-api/internal/models"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		/* process request */
		c.Next()

		if len(c.Errors) > 0 {
			/* Convert to APIError */
			var err models.APIError
			err.FromError(c.Errors.Last().Err)
			c.JSON(err.Status, err)
		}
	}
}
