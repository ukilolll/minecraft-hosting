package controllborad

import (
	"fmt"
	db "github/ukilolll/minecraft/database"
	"github/ukilolll/minecraft/pkg"
	"log"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var (
	HosterDatas []db.Hosters
	HosterNows  = make(hosterNows)
)

var (
	RunningBoard = ioBoard{Mu: sync.RWMutex{}, Board: make(board)}
	Clients      = ioClient{Mu: sync.RWMutex{}, Client: make(map[uuid.UUID]ClientInfo)}
	// just for read only
	mu        sync.RWMutex
	Services  []ServicesBody
	payTime   = 1 * time.Hour
	checkTime = 1 * time.Minute
)

func RunBoard() {
	Services = getServices()
	HosterDatas = getHosterDatas()
	HosterNows = getHosterNows()


	userCoinMap := loadUsersToBoard()
	containersData := loadContainersToBoard()

	// 3) LOOP 1 – ใส่ users ก่อน
	for userId, coin := range userCoinMap {
		RunningBoard.Write(userId, &userInfo{
			Coin:    coin,
			ConInfo: make([]containerInfo, 0),
		})
	}

	// 4) LOOP 2 – ใส่ container ตาม userId
	for _, v := range containersData {

		// ถ้า user ไม่มีใน usersMap ข้ามไป
		u, ok := RunningBoard.Read(v.UserId)
		if !ok {
			continue
		}

		RunningBoard.Edit(func(b *board) {
			u.ConInfo = append(u.ConInfo, containerInfo{
				ContainerId: v.ContainerId,
				Price:       v.Price,
				ServiceId:   v.ServiceId,
				HosterName:  v.HosterName,
				Port:        v.Port,
				PayTime:     time.Now().Add(payTime),
			})
		})
	}

	//change Hosters specNow
	for _, user := range RunningBoard.Board{
	for _, con := range user.ConInfo {
		//get serviceData ของแต่ล่ะ container
		ServiceData , ok := GetServiceData(con.ServiceId)
		if !ok {
			log.Panic("incorect service id")
		}
		//เพิ่ม spec ของ hoster ใน HosterNows ตาม containers ที่ใช้งานอยู่
		data , ok := HosterNows.Get(con.HosterName)
		if !ok {
			log.Panic("host data not match hoster name: " + con.HosterName)
		}

		updateData := HosterNow{
			Cpu: data.Cpu + ServiceData.Cpu,
			Memory: data.Memory + ServiceData.Memory,
			MaxServer: data.MaxServer + 1,
		}
		err := HosterNows.Update(con.HosterName ,updateData)
		if err != nil {
			log.Panic(err.Error())
		}


		}
	}

	//print start board data
	log.Printf("all container (data value):\n %v \n",containersData)
	log.Printf("HosterNows %v \n",HosterNows)

	for userID, user := range RunningBoard.Board {
		log.Printf("User ID: %v\n  Coin: %.2f\n  Containers:", userID, user.Coin)
		for _, c := range user.ConInfo {
			fmt.Printf("	ID: %d, Service: %d, Price: %.2f, serverName: %v, Port: %d, PayTime: %s\n",
				c.ContainerId, c.ServiceId, c.Price,c.HosterName, c.Port, c.PayTime.Format(time.RFC3339))
		}
	}

	ticker := time.NewTicker(checkTime)
	for {
	select { //case for รับ(<-) channal
		// check for check bill every minute
		case <-ticker.C:
			RunningBoard.Range(func(bk uuid.UUID, bv *userInfo) {
				for ci, cv := range bv.ConInfo {
					//check bill
					if cv.PayTime.UnixMilli() < time.Now().UnixMilli() {
						log.Println("check bill time")
						remainCoin := Round2Decimal(bv.Coin - cv.Price)

						if remainCoin < 0 {
							KillContainer(cv.ContainerId,bk)
						} else {//change users coin in board an database
							
							RunningBoard.Edit(func(b *board) {
								(*b)[bk].Coin = remainCoin
								(*b)[bk].ConInfo[ci].PayTime = (*b)[bk].ConInfo[ci].PayTime.Add(payTime)
							})

							updateUserCoin(bk, remainCoin, db.DB)
							//update next payment time if user in monitor page
							info, ok := Clients.Read(bk)
							if ok && info.ContainerId == cv.ContainerId {
								log.Println("send monitor")
								//ToDo: send this data to hoster to sent time
								// sendtime(&mu, bv.ConInfo[ci].PayTime.Format(time.RFC3339))
							}
						}
						
						log.Printf("userid:%v , useinfomation:%v", bk, bv)
					}
				}

			})

	}
	}
}

func ReadBorad() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error { 
		var body readBoardBody
		err := ctx.BindJSON(&body)
		if err != nil {
			return pkg.NewHttpError(400 , err.Error())
		}

		if !validApiKey(body.ApiKey){
			return pkg.NewHttpError(403 ,"invalid api key")
		}

		boardData, ok := RunningBoard.Read(body.UserId)
		if !ok {
			return pkg.NewHttpError(404 , "notFound this userId")
		}

		var payTime string

		for _, v := range boardData.ConInfo {
			if v.ContainerId == body.ContainerId {
				payTime = v.PayTime.Format(time.RFC3339)
				break
			}
		}

		response := readBoardResp{
			Paytime: payTime,
		}

		ctx.JSON(200,response)
		return nil

	})
}

func ReadClient() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error { 
		var body readBody
		err := ctx.BindJSON(&body)
		if err != nil {
			return pkg.NewHttpError(400 , err.Error())
		}

		if !validApiKey(body.ApiKey){
			return pkg.NewHttpError(403  , "invalid api key")
		}

		data , ok := Clients.Read(body.UserId)
		if !ok {
			return pkg.NewHttpError(400 , "not found this user data")
		}

		ctx.JSON(200,data)
		return nil

	})
}

func WriteClient() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error { 
		var body writeBody
		err := ctx.BindJSON(&body)
		if err != nil {
			return pkg.NewHttpError(400 , err.Error())
		}

		if !validApiKey(body.ApiKey){
			return pkg.NewHttpError(403  , "invalid api key")
		}

		log.Println(body.ClientInfo)
		if (body.ClientInfo.ContainerId == 0){
			return pkg.NewHttpError(400  , "containerId can't lower than 0")
		}

		Clients.Write(body.UserId , body.ClientInfo)
		ctx.JSON(200,gin.H{"msg":"success"})
		return nil

	})
}

func DeleteClient() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error { 
		var body DeleteBody
		err := ctx.BindJSON(&body)
		if err != nil {
			return pkg.NewHttpError(400 , err.Error())
		}

		if !validApiKey(body.ApiKey){
			return pkg.NewHttpError(403  , "invalid api key")
		}

		Clients.Edit(func(b *Client) {
			delete((*b), body.UserId)
		})

		ctx.JSON(200,gin.H{"msg":"success"})
		return nil

	})
}

func GetUserAndContainerId() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {

		var body getInitHosterBody
		if err := ctx.BindJSON(&body); err != nil {
			return pkg.NewHttpError(400, err.Error())
		}

		if !validApiKey(body.ApiKey) {
			return pkg.NewHttpError(403, "invalid api key")
		}

		var containers []db.Containers

		err := db.DB.
			Select("id", "user_id").
			Where("is_activated = ? AND server_name = ?", true, body.ServerName).
			Find(&containers).Error
		if err != nil {
			return err
		}

		result := make(map[uuid.UUID][]uint)

		for _, c := range containers {
			result[c.UserID] = append(result[c.UserID], c.ID)
		}

		ctx.JSON(200,gin.H{"data":result})

		return nil
	})
}
