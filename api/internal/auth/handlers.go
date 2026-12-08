package auth

import (
	"errors"
	"net/http"
	"online-store-api/internal/mail"
	"online-store-api/internal/models"
	auth_repositories "online-store-api/internal/repositories/auth"

	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
)

/*
 * Verify handler for a session verification endpoint
 */
func SessionVerifyHandler(c *gin.Context) {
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

func RequestVerificationHandler(tokens *auth_repositories.TokenRepository,
	mhandler *mail.MailHandler) func(g *gin.Context) {
	return func(g *gin.Context) {
		/* must pass the user to verify */
		var user models.User
		if err := g.Bind(&user); err != nil {
			g.JSON(http.StatusBadRequest, models.BadRequest(err))
			return
		}

		/* check if user is verified */
		if user.Verified {
			g.JSON(http.StatusOK, gin.H{
				"message": "user is already verified!",
			})
			return
		}

		/* create verification */
		err := RequestVerification(g.Request.Context(), tokens, &user, mhandler)
		if err != nil {
			g.JSON(http.StatusInternalServerError, models.InternalServerError(err))
			return
		}

		g.JSON(http.StatusCreated, gin.H{})
	}
}
