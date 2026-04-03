package controllborad

import (
	db "github/ukilolll/minecraft/database"
	"log"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func getServices() []ServicesBody{
	var services []db.Services
	result := db.DB.Find(&services)
	if result.Error != nil {
		log.Panic(result.Error)
	}

	var data []ServicesBody
	for _, v := range services{
		data = append(data, ServicesBody{
			ID: v.ID,
			Name: v.Name,
			Cpu: v.Cpu,
			Memory: v.Memory,
			Storage: v.Storage,
			Price: v.Price,
		})
	}
	return data
}

func loadUsersToBoard() map[uuid.UUID]float64 {
	type userRow struct {
		ID   uuid.UUID
		Coin float64
	}

	var rows []userRow
	err := db.DB.Table("users").
		Select("id, coin").
		Find(&rows).Error
	if err != nil {
		log.Panic(err)
	}

	userCoinMap := make(map[uuid.UUID]float64)
	for _, r := range rows {
		userCoinMap[r.ID] = r.Coin
	}
	return userCoinMap
}

func loadContainersToBoard() []result {
	var data []result

	err := db.DB.
		Table("containers").
		Select(`
			containers.id AS container_id,
			containers.user_id AS user_id,
			services.id AS service_id,
			services.price AS price,
			containers.server_name AS hoster_name,
			containers.port AS port
		`).
		Joins("INNER JOIN services ON services.id = containers.service_id").
		Where("containers.is_activated = ?", true).
		Scan(&data).Error

	if err != nil {
		log.Panic(err)
	}

	return data
}


func getUsersCoin(id uuid.UUID) float64 {
	var coin float64
	err := db.DB.Raw("select coin from users where id = ?", id).Scan(&coin).Error
	if err != nil {
		log.Panic(err)
	}
	return coin
}

func updateUserCoin(id uuid.UUID ,coin float64,trans *gorm.DB) error{
	return trans.Exec("UPDATE users SET coin = ? WHERE id = ?", coin, id).Error
}