package auth

import (
	"errors"
	"net/http"
	"online-store-api/internal/models"

	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
)

func VerifyHandler(c *gin.Context) {
	v, ok := c.Get(identityKey)
	user, isUser := v.(*models.User)
	if !ok || !isUser {
		c.JSON(http.StatusUnauthorized, models.Unauthorized(errors.New("no / invalid session")))
	}
	claims := jwt.ExtractClaims(c)
	c.JSON(http.StatusOK, gin.H{
		"username":   user.Username,
		"role":       user.Role,
		"expires_at": claims["exp"],
	})
}
