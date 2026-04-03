package auth

import (
	"context"
	// "encoding/json"
	"errors"
	"fmt"
	db "github/ukilolll/minecraft/database"
	"github/ukilolll/minecraft/pkg"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	// "github.com/gin-contrib/sessions/cookie"
)

var (
	env = pkg.Env
)

var (
	oauthStateString = env.OAUTHSTATE_STRING

	discordOauthConfig = &oauth2.Config{
		ClientID:     env.OAUTH2_CLIENT_ID_DISCORD,
		ClientSecret: env.OAUTH2_CLIENT_SECRET_DISCORD,
		RedirectURL:  fmt.Sprintf("%v/auth/discord/callback", env.HOST),
		//ขอสิทธิ์ทำอะไรบ้าง
		Scopes: []string{"identify", "email"},
		// link OAuth Server
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://discord.com/oauth2/authorize", //for redirect user to login and allow permission ตาม Scopes
			TokenURL: "https://discord.com/api/oauth2/token", //for เอา authCode ไปแลก Access Token (ยิง POST ไปที่ Google Token Endpoint)
		},
	}
	googleOauthConfig = &oauth2.Config{
		ClientID:     env.OAUTH2_CLIENT_ID_GOOGLE,
		ClientSecret: env.OAUTH2_CLIENT_SECRET_GOOGLE,
		RedirectURL:  fmt.Sprintf("%v/auth/google/callback", env.HOST),
		Scopes:       []string{"profile", "email"},
		// Scopes:       []string{"https://www.googleapis.com/auth/userinfo.profile", "https://www.googleapis.com/auth/userinfo.email"},
		Endpoint: google.Endpoint,
	}
	lineOauthConfig = &oauth2.Config{
		ClientID:     env.OAUTH2_CLIENT_ID_LINE,
		ClientSecret: env.OAUTH2_CLIENT_SECRET_LINE,
		RedirectURL:  fmt.Sprintf("%v/auth/line/callback", env.HOST),
		Scopes:       []string{"openid", "email"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://access.line.me/oauth2/v2.1/authorize",
			TokenURL: "https://api.line.me/oauth2/v2.1/token",
		},
	}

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

	reErr = errors.New("")
)

// https://discord.com/oauth2/authorize?client_id=1365612675639410718&response_type=code&redirect_uri=https%3A%2F%2Fcursor.brownyrollz.in.th%2Fauth%2Fdiscord%2Fcallback&scope=identify+email
// response_type หลายแบบ
func DiscordLogin() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		url := discordOauthConfig.AuthCodeURL(oauthStateString, oauth2.AccessTypeOffline)
		ctx.JSON(200, gin.H{
			"url": url,
		})
	}
}

// `https://access.line.me/oauth2/v2.1/authorize?access_type=offline&client_id=2007334988&
// redirect_uri=http%3A%2F%2Flocalhost%3A8080%2Fauth%2Fline%2Fcallback&response_type=code&scope=profile&state=`+ oauthStateString
func LineLogin() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		url := lineOauthConfig.AuthCodeURL(oauthStateString, oauth2.AccessTypeOffline)
		ctx.JSON(200, gin.H{
			"url": url,
		})
	}
}
func GoogleLogin() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		url := googleOauthConfig.AuthCodeURL(oauthStateString, oauth2.AccessTypeOffline)
		ctx.JSON(200, gin.H{
			"url": url,
		})
	}
}
func callback(url, hostname string, config *oauth2.Config, getUserId func(*callbackFunc) (string, error)) gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		url := url
		authConfig := config

		token, err := getToken(ctx, url, authConfig)
		if err != nil {
			return err
		}

		//แต่ล่ะ host ทำไม่เหมือนกัน
		authId, err := getUserId(&callbackFunc{
			token:      token,
			authConfig: authConfig,
			url:        url,
			ctx:        ctx,
		})
		if err != nil {
			return err
		}

		trans := db.DB.Begin()
		defer trans.Rollback()

		user, err := CreateUser(trans, authId, hostname)
		if err != nil {
			return err
		}
		var reURL = fmt.Sprintf("%v/username", env.ORIGIN)
		var cookie = authCookie

		err = sendCookie(ctx, user.Id, cookie)
		if err != nil {
			return err
		}
		trans.Commit()
		ctx.Redirect(http.StatusFound, reURL)
		return nil
	})
}

// these url use token for get userdata
func GoogleCallback() gin.HandlerFunc {
	return callback("https://www.googleapis.com/oauth2/v2/userinfo", "google", googleOauthConfig,
		func(c *callbackFunc) (string, error) {
			client := c.authConfig.Client(context.Background(), c.token)

			resp, err := client.Get(c.url)
			defer resp.Body.Close()

			userInfo, err := decodeUserInfo(c.ctx, resp)
			if err != nil {
				return "", err
			}

			userId := userInfo["id"].(string)
			//log.Println("userid: ", userId)
			return userId, nil
		})
}

// "https://discord.com/api/v10/oauth2/token/revoke"
func DiscordCallback() gin.HandlerFunc {
	return callback("https://discord.com/api/v10/users/@me", "discord", discordOauthConfig,
		func(c *callbackFunc) (string, error) {
			req, _ := http.NewRequest("GET", c.url, nil)
			req.Header.Set("Authorization", "Bearer "+c.token.AccessToken)
			client := &http.Client{}
			resp, err := client.Do(req)
			// data := fmt.Sprintf("token=%s&token_type_hint=access_token", token)
			// body := bytes.NewBufferString(data)

			// req, err := http.NewRequest("POST", url, body)
			// if err != nil {
			// 	panic(err)
			// }

			// req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			// // Set Basic Auth manually (same as Python's "auth=(client_id, client_secret)")
			// auth := base64.StdEncoding.EncodeToString([]byte(authConfig.ClientID + ":" + authConfig.ClientSecret))
			// req.Header.Set("Authorization", "Basic "+auth)

			// client := &http.Client{}
			// resp, err := client.Do(req)
			// if pkg.IsServerErr(ctx,err){return}
			// defer resp.Body.Close()
			userInfo, err := decodeUserInfo(c.ctx, resp)
			if err != nil {
				return "", err
			}
			userId := userInfo["id"].(string)
			log.Println("userid: ", userId)
			return userId, nil
		})
}

func LineCallback() gin.HandlerFunc {
	return callback("https://api.line.me/oauth2/v2.1/userinfo", "line", lineOauthConfig,
		func(c *callbackFunc) (string, error) {
			client := c.authConfig.Client(context.Background(), c.token)
			resp, err := client.Get(c.url)
			defer resp.Body.Close()

			userInfo, err := decodeUserInfo(c.ctx, resp)
			if err != nil {
				return "", err
			}
			userId := userInfo["sub"].(string)
			log.Println("userid: ", userId)
			return userId, nil
		})
}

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

func CheckLogin() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"msg": "authenticated"})
	}
}

func Logout() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		unSendCookie(ctx, authCookie)
		ctx.JSON(200, gin.H{"msg": "logout success"})
	}
}
