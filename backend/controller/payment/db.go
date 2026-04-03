package payment

import (
	borad "github/ukilolll/minecraft/controller/container/controlBorad"


	"github.com/google/uuid"
	"gorm.io/gorm"
)

func getUsersCoin(db  *gorm.DB , id uuid.UUID) (float64 , error){
	var coin float64
	v, ok := borad.RunningBoard.Read(id)
	if ok{
		return v.Coin , nil
	}

	err := db.Raw("select coin from users where id = ?", id).Scan(&coin).Error
	if err != nil {
		return 0, err
	}
	return coin,nil
}