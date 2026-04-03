package manage

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path"

	"github.com/google/uuid"
	"github.com/ukilolll/hoster/controllers/monitor"
	"github.com/ukilolll/hoster/pkg"
	pb "github.com/ukilolll/hoster/proto"
)

type ManageController struct {
    pb.UnimplementedManageServer
}

func (ManageController) HostServer(ctx context.Context, req *pb.HostServerReq) (*pb.HostServerResp, error) {
	//pop port for use
	log.Println("get HostServer")
	len := len(pkg.Ports)
	if len == 0 {
		return &pb.HostServerResp{Error: pkg.GrpcServerError("not have port to open server")} , nil
	}
	//port ports array
	port := pkg.Ports[len-1]
	pkg.Ports = pkg.Ports[:len-1]

	//todo: add this exec in queue
	cmd := exec.Command(
		"docker", "run", "-d", "-it",
		"--name", fmt.Sprintf("server-%v", req.GetContainerId()),
		"--memory", fmt.Sprintf("%vGB", req.GetMemory()),
		"--cpus", fmt.Sprintf("%v", req.GetCpu()),
		// "--storage-opt", fmt.Sprintf("size=%vG",Info.Storage),
		// "-e", fmt.Sprintf("VERSION=%v", Info.MinecraftVersion),   // e.g., "1.20.4"
		// "-e", fmt.Sprintf("TYPE=%v", Info.ModLoader),             // e.g., "FORGE", "FABRIC", "PAPER"
		"-e", "EULA=true",
		"-p", fmt.Sprintf("%v:25565", port),
		"-v", fmt.Sprintf("%v\\volume-%v:/data", pkg.Env.DIRPATH, req.GetContainerId()),
		"itzg/minecraft-server",
	)

	output, err := cmd.CombinedOutput()
	cmd.Wait()
	log.Println(string(output))
	if err != nil {
		return &pb.HostServerResp{Error: pkg.GrpcServerError("can't create container")} , nil
	}

	userId , err := uuid.Parse(req.GetUserId())
	if err != nil {
		return &pb.HostServerResp{Error: pkg.GrpcServerError("can't Parse userId")} , nil
	}
	monitor.UserAndContainerId.Add(userId , uint(req.GetContainerId()))

	return &pb.HostServerResp{
		Error: &pb.Error{Type: pb.ErrorType_ERROR_NONE} ,
		Port: uint32(port) ,
		} , nil
}


func (ManageController) DeleteServer(ctx context.Context, req *pb.DeleteServerReq) (*pb.DeleteServerResp, error){
	log.Println("get DeleteServer")

	cmd := exec.Command("docker", "rm", "-f", fmt.Sprintf("server-%v", req.GetContainerId()))

	data, err := cmd.CombinedOutput()
	cmd.Wait()
	log.Println(string(data))
	if err != nil {
		return &pb.DeleteServerResp{Error: pkg.GrpcServerError(err.Error())} ,nil
	}


	err = os.RemoveAll(path.Join(pkg.Env.DIRPATH , fmt.Sprintf("volume-%v",req.GetContainerId()) ) )
	if err != nil {
		return &pb.DeleteServerResp{Error: pkg.GrpcServerError(err.Error())} ,nil
	}

	userId, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return &pb.DeleteServerResp{Error: pkg.GrpcServerError("can't Parse userId")} , nil
	}

	monitor.UserAndContainerId.Delete(userId,uint(req.GetContainerId()))

	return &pb.DeleteServerResp{Error: &pb.Error{Type: pb.ErrorType_ERROR_NONE}} , nil
	
}