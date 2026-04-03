package pkg

import (
	"fmt"
	"log"

 	pb "github/ukilolll/minecraft/proto"
	"google.golang.org/grpc"
)

type GRPCClient struct {
	ManageClient pb.ManageClient
	MonitorClient pb.MonitorClient
	Conn   *grpc.ClientConn
}


func NewGrpcClient(HostName string) *GRPCClient {
	conn, err := grpc.Dial(HostName, grpc.WithInsecure())
	if err != nil {
		log.Fatal(err)
	}

	return &GRPCClient{
		ManageClient: pb.NewManageClient(conn),
		MonitorClient: pb.NewMonitorClient(conn),
		Conn:   conn,
	}
}

func HandleGrpcError(e *pb.Error) error {
    if e == nil {
        return nil
    }

    switch e.Type {
    case pb.ErrorType_ERROR_NONE:
        return nil

    case pb.ErrorType_ERROR_HTTP:
        return NewHttpError(int(e.HttpStatus), e.Message)

    case pb.ErrorType_ERROR_SERVER:
        return fmt.Errorf("hoster server error: %s", e.Message)

    default:
        return fmt.Errorf("unknown error: %s", e.Message)
    }
}

