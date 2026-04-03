package monitor

import (
	"fmt"
	board "github/ukilolll/minecraft/controller/container/controlBorad"
	"github/ukilolll/minecraft/pkg"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CheckConainerAuth() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		id, err := uuid.Parse(ctx.GetString("userId"))
		if err != nil {
			ctx.Abort()
			return err
		}

		containerId, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
		if err != nil {
			ctx.Abort()
			return pkg.HttpError{Code: 400, Msg: "invalid id fomat"}
		}

		if !board.IsConAuthorize(id, uint(containerId)) {
			ctx.Abort()
			return pkg.HttpError{Code: 401, Msg: "don't have permission for this container"}
		}

		ctx.Set("conId", fmt.Sprintf("%v", containerId))
		ctx.Next()
		return nil
	})
}
