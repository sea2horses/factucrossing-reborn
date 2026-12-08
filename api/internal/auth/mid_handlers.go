package auth

import (
	"errors"
	"net/http"
	"online-store-api/internal/logs"
	"online-store-api/internal/models"
	"online-store-api/internal/repositories"
	"online-store-api/internal/repositories/repos"
	"online-store-api/internal/validation"
	"strings"

	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/appleboy/gin-jwt/v3/core"
	"github.com/gin-gonic/gin"
	gojwt "github.com/golang-jwt/jwt/v5"
)

const userKey string = "user"

func payloadFunc() func(data any) gojwt.MapClaims {
	return func(data any) gojwt.MapClaims {
		if v, ok := data.(*models.User); ok {
			return gojwt.MapClaims{
				identityKey: v.Username,
				roleKey:     v.Role,
				verifiedKey: v.Verified,
			}
		}
		return gojwt.MapClaims{}
	}
}

func identityHandler() func(c *gin.Context) any {
	return func(c *gin.Context) any {
		claims := jwt.ExtractClaims(c)
		/* comma-ok so a malformed token can't panic the server */
		username, _ := claims[identityKey].(string)
		roleStr, _ := claims[roleKey].(string)
		verified, _ := claims[verifiedKey].(bool)
		return &models.User{
			Username: username,
			Role:     models.ParseRole(roleStr),
			Verified: verified,
		}
	}
}

func authenticator(repos *repos.Repos) func(c *gin.Context) (any, error) {
	return func(c *gin.Context) (any, error) {
		var login models.LoginRequest
		if err := c.ShouldBind(&login); err != nil {
			return nil, err
		}

		/* validate the fields */
		err := validation.Validate(&login)
		if err != nil {
			return nil, models.BadRequest(err)
		}

		user, err := LoginUser(c.Request.Context(), repos, &login)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return nil, models.Unauthorized(jwt.ErrFailedAuthentication)
			}
			return nil, models.Unauthorized(err)
		}

		c.Set(userKey, user)
		return user, nil
	}
}

func authorizator() func(c *gin.Context, data any) bool {
	return func(c *gin.Context, data any) bool {
		user, ok := data.(*models.User)
		if !ok {
			return false
		}

		path := c.Request.URL.Path

		logs.Logger().Debug("authorization check!", "user", user.Username, "role", user.Role, "path", path, "method", c.Request.Method)

		/* TODO: do something more fancy for authentication */
		if user.Role == models.ADMIN {
			return true
		}

		if strings.HasPrefix(path, "/auth/session/") {
			return true
		}

		if !user.Verified {
			return false
		}

		/* all auth and user paths MUST be accessible by everyone! */
		if strings.HasPrefix(path, "/user/") || strings.HasPrefix(path, "/auth/") {
			return true
		}

		// default: deny access
		return false
	}
}

func unauthorized() func(c *gin.Context, code int, message string) {
	return func(c *gin.Context, code int, message string) {
		c.JSON(
			code,
			models.Unauthorized(errors.New(message)),
		)
	}
}

func loginresponse(c *gin.Context, token *core.Token) {
	result, ok := c.Get(userKey)
	user, ok := result.(*models.User)
	if !ok {
		c.JSON(http.StatusInternalServerError, models.InternalServerError(errors.New("could not retrieve user to build response")))
	}
	c.Header("access", token.AccessToken)
	c.Header("refresh", token.RefreshToken)
	c.JSON(http.StatusOK, user)
}
