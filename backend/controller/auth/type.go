package auth

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
)

type cookie struct {
	Name string
	Time time.Duration
	Http bool
}

type claims struct {
	Id uuid.UUID `json:"id"`
	jwt.RegisteredClaims
}

type callbackFunc struct {
	ctx        *gin.Context
	token      *oauth2.Token
	authConfig *oauth2.Config
	url        string
}

type UsernameBody struct {
	Name string `json:"name" form:"name" binding:"required"`
}
