package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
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


type UsernameBody struct {
	Name string `json:"name" form:"name" binding:"required"`
}
