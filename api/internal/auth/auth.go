package auth

import (
	"net/http"
	"online-store-api/internal/environment"
	"online-store-api/internal/repositories/repos"
	"time"

	jwt "github.com/appleboy/gin-jwt/v3"
)

var (
	identityKey = "id"
	roleKey     = "role"
	verifiedKey = "verified"
)

const (
	JWT_Realm           string        = "online-store-api"
	JWT_Access_Timeout  time.Duration = time.Minute * 15
	JWT_Refresh_Timeout time.Duration = time.Hour * 3
)

func AuthMiddleware(repos *repos.Repos) *jwt.GinJWTMiddleware {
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
		LoginResponse:   loginresponse,
		IdentityHandler: identityHandler(),
		Authenticator:   authenticator(repos),
		Authorizer:      authorizator(),
		Unauthorized:    unauthorized(),
		PayloadFunc:     payloadFunc(),
		TimeFunc:        time.Now,
	}
}
