package pkg

import (
	"log"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)


var(
	InvalidBody = HttpError{Code: 400,Msg: "invalid body"}
	Unauthorized = HttpError{Code: http.StatusUnauthorized , Msg: "Unauthorized"}	
	Success = HttpError{Code: 200 , Msg: "Success"}
)

//interface error
type HttpError struct {
	Code int
	Msg  string
	
}
func (e HttpError) Error() string {
	return e.Msg
}

// implement error struct
func NewHttpError(code int, msg string) error {
	return HttpError{Code: code, Msg: msg}
}

type Handler func(ctx *gin.Context) error
//wait this is just fucking try catch
func  NewHandler(h Handler) gin.HandlerFunc{
	return func(ctx *gin.Context){
		err := h(ctx)
		if err != nil {
			if httpErr, ok := err.(HttpError); ok {
				ctx.JSON(httpErr.Code, gin.H{"msg":httpErr.Msg })
			} else {
				ctx.JSON(500, gin.H{"msg": "internal server error"})
				log.Println(err.Error())
				log.Printf("[STACK TRACE]\n%s", debug.Stack())
			}
		}
	}
}