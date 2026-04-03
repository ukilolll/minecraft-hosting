package monitor

import (
	"github/ukilolll/minecraft/pkg"

	"github.com/gin-gonic/gin"
)

func EndpoiotCheckAuth() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		ctx.JSON(200 ,gin.H{"Msg": "have permission"})
		return nil
	})
}