package pkg

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func ValidateData[T any](ctx *gin.Context) (uuid.UUID, T, error) {
	userId, err := uuid.Parse(ctx.GetString("userId"))
	if err != nil {
		var empty T
		return uuid.Nil, empty, err
	}

	var body T
	err = ctx.Bind(&body)
	if err != nil {
		var empty T
		return uuid.Nil, empty, NewHttpError(400, err.Error())
	}

	return userId, body, nil
}

func ServerLog() {

}

type HosterData struct {
	Name   string
	Domain string
}

func TesthandleHosterWork() HosterData {
	return HosterData{
		Name:   "pi",
		Domain: "localhost:50051",
	}
}
