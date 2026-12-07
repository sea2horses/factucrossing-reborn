package internal

import (
	"context"
	"errors"
	"net/http"
	"online-store-api/internal/models"
	"strings"
	"time"

	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
	gojwt "github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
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

func AuthMiddleware() *jwt.GinJWTMiddleware {
	return &jwt.GinJWTMiddleware{
		Realm: "online-store-api",

		Key:            []byte(Env().JWTSecret),
		Timeout:        JWT_Access_Timeout,
		MaxRefresh:     JWT_Refresh_Timeout,
		SecureCookie:   true,
		CookieHTTPOnly: true,
		CookieSameSite: http.SameSiteStrictMode,
		SendCookie:     true,

		IdentityKey:     identityKey,
		IdentityHandler: identityHandler(),
		Authenticator:   authenticator(),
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
		role := claims[roleKey].(models.Role)
		return &models.User{
			Username: username,
			Role:     role,
		}
	}
}

func authenticator() func(c *gin.Context) (any, error) {
	return func(c *gin.Context) (any, error) {
		var login models.LoginRequest
		if err := c.Bind(&login); err != nil {
			return nil, err
		}

		/* validate the fields */
		err := Validate(&login)
		if err != nil {
			return nil, models.BadRequest(err)
		}

		username := login.Username
		password := login.Password

		/* let's check our database for this user */
		user, err := gorm.G[models.User](DB()).Select("WHERE username = %s", username).First(context.Background())
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, models.Unauthorized(jwt.ErrFailedAuthentication)
			}
			return nil, models.Unauthorized(err)
		}

		/* user does exist! */

		/* check if password hash and current password match */
		if err = bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(password)); err != nil {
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

func unauthorized() func(c *gin.Context, code int, message string) {
	return func(c *gin.Context, code int, message string) {
		c.JSON(
			code,
			models.Unauthorized(errors.New(message)),
		)
	}
}
