package controllborad

import (
	// "errors"
	"context"
	"fmt"
	"github/ukilolll/minecraft/database"
	db "github/ukilolll/minecraft/database"
	"github/ukilolll/minecraft/pkg"
	"github/ukilolll/minecraft/proto"
	"log"
	"math"
	"strconv"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func Round2Decimal(num float64) float64 {
	return math.Round(num*100) / 100
}


func mapEnvInt(s string) int{
	i , err := strconv.ParseInt(s,10,64)
	if err != nil {
		log.Panic("can't convert env to int")
	}
	return int(i)
}

func AddContainer(userId uuid.UUID, conId uint, hostName string, serviceData ServicesBody, trans *gorm.DB) error {
	var uesrCoin float64
	v, ok := RunningBoard.Read(userId)
	if !ok {
		return fmt.Errorf("can't read user data")
	}
	uesrCoin = v.Coin

	remainCoin := uesrCoin - serviceData.Price
	err := updateUserCoin(userId, remainCoin, trans)
	if err != nil {
		return err
	}

	if _, ok := RunningBoard.Read(userId); !ok {
		addData := &userInfo{
			Coin:    uesrCoin,
			ConInfo: make([]containerInfo, 0),
		}
		RunningBoard.Write(userId, addData)
	}

	RunningBoard.Edit(func(b *board) {
	(*b)[userId].ConInfo =
		append((*b)[userId].ConInfo, containerInfo{
			ContainerId: conId,
			Price:       serviceData.Price,
			PayTime:     time.Now().Add(payTime),
			ServiceId: serviceData.ID,
			HosterName: hostName,
		})
	})

	return nil
}

func GetContainers(id uuid.UUID) []containerInfo {
	v, ok := RunningBoard.Read(id)
	if !ok {
		return nil
	}

	return v.ConInfo
}

func UpdateCoin(id uuid.UUID, coin float64) {
	_, ok := RunningBoard.Read(id)
	if !ok {
		return
	}
	
	RunningBoard.Edit(func(b *board) {
		(*b)[id].Coin = coin
	})
	
}
func GetServiceData(ServiceId uint) (ServicesBody , bool){
var bookService ServicesBody
	flag := false
	for i, v := range Services {
		if ServiceId == v.ID {
			flag = true
			bookService = Services[i]
			break
		}
	}
	return  bookService , flag
}

func IsConAuthorize(id uuid.UUID, conId uint) bool {
	flag := false
	boardData, ok := RunningBoard.Read(id)
	if !ok {
		return false
	}
	for _, v := range boardData.ConInfo {
		if v.ContainerId == conId {
			flag = true
			break
		}
	}
	return flag
}

func KillContainer(conId uint, userId uuid.UUID) error {
	trans := db.DB.Begin()
	defer trans.Rollback()

	IsActivated := false
	err := trans.Model(&db.Containers{}).
		Where("id = ?", conId).
		UpdateColumns(&db.Containers{
			IsActivated: &IsActivated,
			DeletedAt:gorm.DeletedAt{Time: time.Now(), Valid: true},
			}).Error
	if err != nil {
		return err
	}

	//delete container in hoster
	server := pkg.TesthandleHosterWork()
	gRpc := pkg.NewGrpcClient(server.Domain)
	defer gRpc.Conn.Close()

	ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)

	res , err := gRpc.ManageClient.DeleteServer(ctx,&proto.DeleteServerReq{
		ContainerId: uint32(conId),
		UserId: userId.String(),
	})
	if err != nil {
		return err
	}
	err = pkg.HandleGrpcError(res.GetError())
	if err != nil {
		return err
	}

	var serviceId uint
	var HosterName string

	RunningBoard.Edit(func(b *board) {
		conns := (*b)[userId].ConInfo
		for i, v := range conns {
			log.Println(v.ContainerId , conId)
			if v.ContainerId == conId {
				serviceId = v.ServiceId
				HosterName = v.HosterName
				log.Println(v.ServiceId,v.HosterName)
				//เอา data container ที่ลบออก
				conns = append(conns[:i], conns[i+1:]...)
				break // Stop because conId is unique
			}
		}
		//ใส่ค่าใหม่
		(*b)[userId].ConInfo = conns

	})

	
	//get  hosterNowDatas
	hosterNow , ok := HosterNows.Get(HosterName)
	if !ok {
		fmt.Errorf("host data not match (hoster name:%v)",hosterNow)
	}

	serviceInfo ,ok := GetServiceData(serviceId)
	if !ok {
		fmt.Errorf("serviceId not found (hoster name:%v)",serviceId)
	}

	//update hosterdataNows in controlboard
	updateData := HosterNow{
		Cpu: hosterNow.Cpu + serviceInfo.Cpu,
		Memory: hosterNow.Memory + serviceInfo.Memory,
		MaxServer: hosterNow.MaxServer + 1,
	}

	err = HosterNows.Update(HosterName,updateData)
	if err != nil {
		return err
	}
	
	trans.Commit()
	return nil
}

func getHosterDatas()  []db.Hosters{
	var hosters []db.Hosters
	err := db.DB.Raw("SELECT * FROM hosters").Scan(&hosters).Error
	if err != nil {
		log.Panic("can't query hoster data")
	}
	return hosters
}

func getHosterNows() hosterNows{
	re := make(hosterNows)
	for _ , hosterData := range HosterDatas {
		re[hosterData.Name] = HosterNow{
			Cpu: 0,
			Memory: 0,
			MaxServer: 0,
		}
	}
	return re
}


func GetHosterData(name string) (database.Hosters , error){
	for _ , hoster := range HosterDatas {
		if hoster.Name == name{
			return  hoster , nil
		}
	}

	return database.Hosters{} , fmt.Errorf("not found hoster data ")
}


func validApiKey(key string) bool{
	if key == "test"{
		return true
	}
	return false
}

