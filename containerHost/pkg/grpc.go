package pkg

import (
	"fmt"

	"github.com/ukilolll/hoster/proto"
)

type GrpcError struct {
	ErrorType    proto.ErrorType
    Message string
    HttpStatus int
}
func (g GrpcError) Error() string {
    return  fmt.Sprintln(g)
}


func GrpcHttpError(status int , message string) *proto.Error {
	return &proto.Error{
        Type: proto.ErrorType_ERROR_HTTP,
        HttpStatus: int32(status),
        Message: message,
    }
}

func GrpcServerError(message string) *proto.Error {
	return &proto.Error{
        Type: proto.ErrorType_ERROR_SERVER,
        Message: message,
    }
}
