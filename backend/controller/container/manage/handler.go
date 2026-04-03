package manage

import (
	"context"
	"fmt"
	board "github/ukilolll/minecraft/controller/container/controlBorad"
	db "github/ukilolll/minecraft/database"
	pb "github/ukilolll/minecraft/proto"
	"log"
	"strconv"
	"sync"
	"time"

	"github/ukilolll/minecraft/pkg"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	// "google.golang.org/protobuf/types/known/timestamppb"
)

var (
	mu          sync.Mutex
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
)

func GetService() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.JSON(200, board.Services)
	}
}

func GetEnpoint() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var data []map[string]any

		for _, hostData := range board.HosterDatas {
			addData := make(map[string]any)
			addData[hostData.Name] = gin.H{
				"endpoint": hostData.HttpEnpoint,
			}
			data = append(data, addData)
		}
		ctx.JSON(200, data)
	}
}

func GetContainers() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		userId, err := uuid.Parse(ctx.GetString("userId"))
		if err != nil {
			return err
		}

		data := board.GetContainers(userId)
		ctx.JSON(200, data)

		return nil
	})
}

func HostServer() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		userId, body, err := pkg.ValidateData[hostBody](ctx)
		if err != nil {
			return err
		}

		//check service`	`
		serviceInfo, ok := board.GetServiceData(body.ServiceId)
		if !ok {
			// handle.SendHttpErr(pkg.HttpError{Code: 400, Msg: "invalid services name"})
			return pkg.NewHttpError(400, "invalid services id")
		}

		//make transition
		trans := db.DB.Begin()
		defer trans.Rollback()

		userCoin, err := getUsersCoin(trans, userId)
		if err != nil {
			return err
		}

		if userCoin < serviceInfo.Price {
			return pkg.NewHttpError(403, "don't have enough coin")
		}

		// handle hoster woke
		server := pkg.TesthandleHosterWork()
		hosterData, err := board.GetHosterData(server.Name)
		if err != nil {
			return err
		}

		log.Println("serviceINfo:",serviceInfo)
		log.Println(hosterData)
		log.Println(board.HosterNows)

		//get  hosterNowData
		hosterNow, ok := board.HosterNows.Get(hosterData.Name)
		if !ok {
			return fmt.Errorf("host data not match (hoster name:%v)", hosterData.Name)
		}

		//check hoster data in controlboard
		if (hosterData.MaxCPU < hosterNow.Cpu+serviceInfo.Cpu) ||
			(hosterData.MaxMemory < hosterNow.Memory+serviceInfo.Memory) ||
			(hosterData.MaxServer < hosterNow.MaxServer+1) {

			return pkg.HttpError{Code: 403, Msg: "server full"}
		}

		IsActivated := true
		container := db.Containers{
			IsActivated: &IsActivated,
			UserID:      userId,
			ServiceID:   serviceInfo.ID,
			ServerName:  server.Name,
		}

		err = trans.Create(&container).Error
		if err != nil {
			return err
		}

		//create container in hoster
		gRpc := pkg.NewGrpcClient(server.Domain)
		defer gRpc.Conn.Close()

		//request to hoster and save port in database
		res, err := gRpc.ManageClient.HostServer(ctx, &pb.HostServerReq{
			Cpu:         uint32(serviceInfo.Cpu),
			Memory:      uint32(serviceInfo.Memory),
			ContainerId: uint32(container.ID),
			UserId:      userId.String(),
		})
		if err != nil {
			return err
		}
		err = pkg.HandleGrpcError(res.GetError())
		if err != nil {
			return err
		}

		//update data in board
		err = board.AddContainer(userId, container.ID, server.Name, serviceInfo, trans)
		if err != nil {
			return err
		}

		err = trans.Model(&db.Containers{}).
			Where("id = ?", container.ID).
			UpdateColumn("port", res.GetPort()).Error
		if err != nil {
			return err
		}

		//update hosterdataNows in controlboard
		updateData := board.HosterNow{
			Cpu:       hosterNow.Cpu + serviceInfo.Cpu,
			Memory:    hosterNow.Memory + serviceInfo.Memory,
			MaxServer: hosterNow.MaxServer + 1,
		}
		err = board.HosterNows.Update(hosterData.Name, updateData)
		if err != nil {
			return err
		}

		trans.Commit()
		ctx.JSON(http.StatusOK, gin.H{
			"message":     "Container created",
			"containerId": container.ID,
		})
		return nil
	})
}

func DeleteServer() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		userId, err := uuid.Parse(ctx.GetString("userId"))
		if err != nil {
			ctx.Abort()
			return err
		}

		contianerId,err:= strconv.ParseUint(ctx.GetString("conId"), 10, 64)
		if err != nil {
			return err
		}

		//all in one function
		err = board.KillContainer(uint(contianerId), userId)
		if err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, gin.H{
			"msg": "Container killed",
		})
		return nil
	})
}
