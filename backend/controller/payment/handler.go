package payment

import (
	board "github/ukilolll/minecraft/controller/container/controlBorad"
	db "github/ukilolll/minecraft/database"
	"github/ukilolll/minecraft/pkg"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func DepositCoin() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		userId, body, err := pkg.ValidateData[body](ctx)
		if err != nil {
			return err
		}

		trans := db.DB.Begin()
		defer trans.Rollback()

		transition := db.Transition{
			UserID:    userId,
			Amount:    body.Amount,
			CreatedAt: time.Now(),
		}
		err = trans.Create(&transition).Error
		if err != nil {
			return err
		}

		oldAmount, err := getUsersCoin(trans, userId)
		if err != nil {
			return err
		}

		NewAmount := board.Round2Decimal(oldAmount + body.Amount)

		err = trans.Model(&db.Users{}).
			Where("id = ?", userId).
			UpdateColumns(&db.Users{
				Coin: NewAmount,
			}).Error
		if err != nil {
			return err
		}

		board.UpdateCoin(userId, NewAmount)
		trans.Commit()

		ctx.JSON(200, gin.H{
			"msg": gin.H{"coin": NewAmount},
		})
		return nil

	})
}

func GetCoin() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		id, err := uuid.Parse(ctx.GetString("userId"))
		if err != nil {
			return err
		}

		coin, err := getUsersCoin(db.DB, id)
		if err != nil {
			return err
		}

		ctx.JSON(200, gin.H{
			"msg": gin.H{"coin": coin},
		})
		return nil
	})
}
