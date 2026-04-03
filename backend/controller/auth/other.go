package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"github/ukilolll/minecraft/pkg"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
)

func generateJWT(id uuid.UUID, c cookie) (string, error) {
	// log.Println(id, username)
	claims := &claims{
		Id: id,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(c.Time)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret) //encode to string
}

func validateJWT(tokenString string) (*claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &claims{}, func(token *jwt.Token) (interface{}, error) {
		// Ensure the signing method is HMAC
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}

// all handle error alreadly
func getToken(ctx *gin.Context, url string, authConfig *oauth2.Config) (*oauth2.Token, error) {
	if ctx.Request.FormValue("state") != oauthStateString {
		return nil, pkg.NewHttpError(http.StatusUnauthorized, "Invalid OAuth state")
	}

	authCode := ctx.Request.FormValue("code")
	token, err := authConfig.Exchange(context.Background(), authCode)
	if err != nil {
		return nil, pkg.NewHttpError(http.StatusUnauthorized, "Invalid OAuth state")
	}
	return token, nil
}

// handle http error
func decodeUserInfo(ctx *gin.Context, resp *http.Response) (map[string]interface{}, error) {
	var userInfo map[string]interface{}
	err := json.NewDecoder(resp.Body).Decode(&userInfo)
	if err != nil {
		return nil, err
	}

	if !(resp.StatusCode == 200) {
		log.Println(userInfo)
		return nil, pkg.NewHttpError(500,"Failed to get user data by token (status code not 200)")
	}
	return userInfo, nil

}

func sendCookie(ctx *gin.Context, userId uuid.UUID, c cookie) error {
	strToken, err := generateJWT(userId, c)
	if err != nil {
		return err // return original error
	}
	// Use http.SetCookie to support SameSite and other advanced options
	http.SetCookie(ctx.Writer, &http.Cookie{
		Name:     c.Name,
		Value:    strToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(c.Time),
	})
	return nil
}
func unSendCookie(ctx *gin.Context, c cookie) {
	http.SetCookie(ctx.Writer, &http.Cookie{
		Name:     c.Name,
		Value:    "",
		Path:     "/",
		HttpOnly: true,  //use this for auth/session cookies.
		Secure:   false, // true for Prevents cookies from being transmitted over insecure HTTP
		MaxAge:   -1,
		SameSite: http.SameSiteLaxMode, // or SameSiteNoneMode if cross-origin
	})
}
