package auth

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ukilolll/hoster/pkg"
)

var (
	env        = pkg.Env
	jwtSecret  = []byte(env.JWT_SECRET)
	authCookie = cookie{
		Name: "auth",
		Time: 14 * 24 * time.Hour,
		Http: true,
	}
	usernameCookie = cookie{
		Name: "username",
		Time: 15 * time.Minute,
		Http: true,
	}
)

func cookieMiddleware(c cookie) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		strToken, err := ctx.Cookie(c.Name)
		if err != nil {
			ctx.String(http.StatusUnauthorized, "cookie not found")
			ctx.Abort()
			return
		}
		claims, err := validateJWT(strToken)
		if err != nil {
			ctx.String(http.StatusUnauthorized, "invalid JWT")
			ctx.Abort()
			return
		}

		ctx.Set("userId", claims.Id.String())
		ctx.Next()
	}
}

func WebsocketMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		strToken, err := ctx.Cookie(authCookie.Name)
		if err != nil {
			ctx.String(http.StatusUnauthorized, "cookie not found")
			ctx.Abort()
			return
		}
		claims, err := validateJWT(strToken)
		if err != nil {
			ctx.String(http.StatusUnauthorized, "invalid JWT")
			ctx.Abort()
			return
		}

		ctx.Set("userId", claims.Id.String())
		ctx.Next()

	}
}

func LoginMiddlewere() gin.HandlerFunc {
	return cookieMiddleware(authCookie)
}
