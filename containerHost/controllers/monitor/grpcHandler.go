package monitor

import (
	pb "github.com/ukilolll/hoster/proto"
)

type MonitorController struct {
    pb.UnimplementedMonitorServer
}

// func (MonitorController) ChangeContainerAmout(ctx context.Context, req *pb.ChangeContainerAmoutReq) (*pb.ChangeContainerAmoutResp, error){
// 	userId,err := uuid.Parse(req.GetUserId())
// 	if err != nil {
// 		return &pb.ChangeContainerAmoutResp{Error: pkg.GrpcServerError("invalid uuid format")} , nil
// 	}
// 	switch req.GetType() {
// 	case pb.ChangeType_ADD:
// 		UserAndContainerId.Add(userId,uint(req.GetContainerId()))
// 	case pb.ChangeType_DELELTE:
// 		UserAndContainerId.Delete(userId,uint(req.GetContainerId()))
// 	default:
// 		return &pb.ChangeContainerAmoutResp{Error: pkg.GrpcServerError("invalid change type")} , nil
// 	}

// 	return &pb.ChangeContainerAmoutResp{Error: &pb.Error{Type: pb.ErrorType_ERROR_NONE}} ,nil
// }


