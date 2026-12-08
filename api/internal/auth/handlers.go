package auth

import (
	"errors"
	"net/http"
	"online-store-api/internal/mail"
	"online-store-api/internal/models"
	"online-store-api/internal/repositories/repos"

	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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

func RequestVerificationHandler(repos *repos.Repos,
	mhandler *mail.MailHandler) func(*gin.Context) {
	return func(c *gin.Context) {
		userId := c.Query("user_id")

		var id uuid.UUID
		var err error
		if id, err = uuid.Parse(userId); len(userId) == 0 || err != nil {
			c.JSON(http.StatusBadRequest, models.BadRequest(errors.New("must pass a valid user_id")))
		}

		/* create verification */
		err = RequestVerification(c.Request.Context(), repos, mhandler, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.InternalServerError(err))
			return
		}

		c.JSON(http.StatusCreated, gin.H{})
	}
}

func ReceiveVerificationHandler(repos *repos.Repos,
	mhandler *mail.MailHandler) func(*gin.Context) {
	return func(c *gin.Context) {
		userId := c.Query("user_id")
		code := c.Query("code")

		var id uuid.UUID
		var err error
		if id, err = uuid.Parse(userId); len(userId) == 0 || err != nil {
			c.JSON(http.StatusBadRequest, models.BadRequest(errors.New("must pass a valid user_id")))
		}

		/* create verification */
		err = ReceiveVerification(c.Request.Context(), repos, mhandler, code, id)
		if err != nil {
			if errors.Is(err, TokenNotGenerated) {
				c.JSON(http.StatusInternalServerError, models.InternalServerError(err))
			} else {
				c.JSON(http.StatusBadRequest, models.BadRequest(err))
			}
			return
		}

		/* now let's mark the user as verified */
		err = repos.Users.MarkUserAsVerified(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.InternalServerError(err))
			return
		}

		c.JSON(http.StatusOK, gin.H{})
	}
}
