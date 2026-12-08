package internal

import (
	"errors"
	"net/http"
	"online-store-api/internal/environment"
	"online-store-api/internal/logs"
	"online-store-api/internal/models"
	"online-store-api/internal/repositories"
	"online-store-api/internal/validation"
	"strings"
	"time"

	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
	gojwt "github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	identityKey = "id"
	roleKey     = "role"
)

const (
	JWT_Realm           string        = "online-store-api"
	JWT_Access_Timeout  time.Duration = time.Minute * 15
	JWT_Refresh_Timeout time.Duration = time.Hour * 3
)

func AuthMiddleware(repos *repositories.Repos) *jwt.GinJWTMiddleware {
	return &jwt.GinJWTMiddleware{
		Realm: "online-store-api",

		Key:            []byte(environment.Env().JWTSecret),
		Timeout:        JWT_Access_Timeout,
		MaxRefresh:     JWT_Refresh_Timeout,
		SecureCookie:   true,
		CookieHTTPOnly: true,
		CookieSameSite: http.SameSiteStrictMode,
		SendCookie:     true,

		IdentityKey:     identityKey,
		IdentityHandler: identityHandler(),
		Authenticator:   authenticator(&repos.Users),
		Authorizer:      authorizator(),
		Unauthorized:    unauthorized(),
		PayloadFunc:     payloadFunc(),
		TimeFunc:        time.Now,
	}
}

func payloadFunc() func(data any) gojwt.MapClaims {
	return func(data any) gojwt.MapClaims {
		if v, ok := data.(*models.User); ok {
			return gojwt.MapClaims{
				identityKey: v.Username,
				roleKey:     v.Role,
			}
		}
		return gojwt.MapClaims{}
	}
}

func identityHandler() func(c *gin.Context) any {
	return func(c *gin.Context) any {
		claims := jwt.ExtractClaims(c)
		username := claims[identityKey].(string)
		roleStr := claims[roleKey].(string)
		role := models.ParseRole(roleStr)
		return &models.User{
			Username: username,
			Role:     role,
		}
	}
}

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

func authenticator(userRepo *repositories.UserRepository) func(c *gin.Context) (any, error) {
	return func(c *gin.Context) (any, error) {
		var login models.LoginRequest
		if err := c.Bind(&login); err != nil {
			return nil, err
		}

		/* validate the fields */
		err := validation.Validate(&login)
		if err != nil {
			return nil, models.BadRequest(err)
		}

		username := login.Username
		password := login.Password

		/* let's check our database for this user */
		user, err := userRepo.FindByUsername(c.Request.Context(), username)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return nil, models.Unauthorized(jwt.ErrFailedAuthentication)
			}
			return nil, models.Unauthorized(err)
		}

		/* user does exist! */

		/* check if password hash and current password match */
		if err = bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(password)); err == nil {
			return user, nil
		}

		return nil, models.Unauthorized(jwt.ErrFailedAuthentication)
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
