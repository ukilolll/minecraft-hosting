package database

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Users struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	OauthID   string
	OauthHost string
	Coin      float64
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

type Containers struct {
	ID          uint
	IsActivated *bool
	ServerName  string
	Port        uint16
	ServiceID   uint
	UserID      uuid.UUID `gorm:"type:uuid"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`

	// Relations
	User     Users    `gorm:"foreignKey:UserID"`
	Service  Services `gorm:"foreignKey:ServiceID"`
}


type Services struct {
	ID        uint
	Name      string
	Cpu       int
	Memory    int
	Storage   int
	Price     float64
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

// select coin , prices ,container.* from users inner join  containers
//on users.id = containers.uesr_id  inner join services
// on services.id = containers.Service_id 
// where Isactivated = true 


type Transition struct {
	ID        uint
	UserID    uuid.UUID `gorm:"type:uuid"`
	Amount    float64
	CreatedAt time.Time `gorm:"autoCreateTime"`

	User Users `gorm:"foreignKey:UserID"`
}


type Hosters struct {
	ID        uint
	Name      string
	HttpEnpoint string
	GrpcEnpoint string 
	GrpcSecret string 
	MaxCPU    int
	MaxMemory int
	MaxServer int
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

