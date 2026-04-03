package auth

import (
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type userData struct {
	Id       uuid.UUID
}

func CreateUser(tx *gorm.DB, oauthId string, oauthHost string) (*userData, error) {
	var id uuid.UUID
	//if select ได้ null error
	err := tx.Raw("SELECT id FROM users WHERE oauth_id = $1 AND oauth_host = $2",
	oauthId, oauthHost).Row().Scan(&id)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			command := "INSERT INTO users(oauth_id, oauth_host, coin, created_at) VALUES($1,$2,$3,$4) RETURNING id;"
			err = tx.Raw(command, oauthId, oauthHost, 0 ,time.Now()).Row().Scan(&id)
			if err != nil {
				return nil, err
			}
			return &userData{Id: id,}, nil
		}
		return nil ,err
	}

	return &userData{Id: id,}, nil
}


