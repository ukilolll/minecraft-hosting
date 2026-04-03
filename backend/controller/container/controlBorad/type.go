package controllborad

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type containerInfo struct{
	HosterName string
	ContainerId uint
	Price float64
	ServiceId uint
	PayTime time.Time
	Port uint16
}
type userInfo struct{
	Coin  float64
	ConInfo []containerInfo
}

type board map[uuid.UUID]*userInfo

type ioBoard struct{
	Board  board
	Mu sync.RWMutex
}
func (b *ioBoard)Read(key uuid.UUID) (*userInfo,bool) {
	b.Mu.RLock()
	defer b.Mu.RUnlock()
	v , ok := b.Board[key]
	return 	v ,ok
}
func (b *ioBoard)Write(key uuid.UUID, value *userInfo)  {
	b.Mu.Lock()
	defer b.Mu.Unlock()
	b.Board[key] = value
}

func (b *ioBoard)Edit(callback func(b *board)){
	b.Mu.Lock()
	callback(&b.Board)
	b.Mu.Unlock()
}

func  (b *ioBoard) Range(callback func(key uuid.UUID , value *userInfo) ){
	b.Mu.RLock()
	for k, v := range (*b).Board {
		callback(k, v)
	}
	b.Mu.RUnlock()
}
type ServicesBody struct{
	ID uint `json:"id"`
	Name string `json:"name"`
	Cpu int `json:"cpu"`
	Memory  int `json:"memory"`
	Storage int `json:"storage"`
	Price float64  `json:"price"`
}

type ClientInfo struct{
	ContainerId uint `json:"container_id" binding:"required"`
}

type Client map[uuid.UUID]ClientInfo
type ioClient struct{
	Client  Client
	Mu sync.RWMutex
}
func (b *ioClient)Read(key uuid.UUID) (ClientInfo,bool) {
	b.Mu.RLock()
	defer b.Mu.RUnlock()
	v , ok := b.Client[key]
	return 	v ,ok
}
func (b *ioClient)Write(key uuid.UUID, value ClientInfo)  {
	b.Mu.Lock()
	defer b.Mu.Unlock()
	b.Client[key] = value
}
func (b *ioClient)Edit(callback func(b *Client)){
	b.Mu.Lock()
	callback(&b.Client)
	b.Mu.Unlock()
}

type Checkbill struct{
	Id uuid.UUID
	Coin float64
}

type result struct {
	HosterName string
	ContainerId uint
	UserId uuid.UUID
	Coin  float64
	Price float64
	ServiceId uint
	Port uint16
}

type HostersSpec struct {
	HosterName uint
	Cpu int
	Memory int
	MaxServer int
}

type readBoardBody struct{
	ApiKey string `json:"api_key" binding:"required"`
	UserId uuid.UUID `json:"user_id" binding:"required"`
	ContainerId uint `json:"container_id" binding:"required"`
}

type readBoardResp struct{
	Paytime string `json:"paytime" binding:"required"`
}

type readBody struct {
	ApiKey string `json:"api_key" binding:"required"`
	UserId uuid.UUID `json:"user_id" binding:"required"`
}

type writeBody struct {
	ApiKey string `json:"api_key" binding:"required"`
	ClientInfo ClientInfo `json:"client_info" binding:"required"`
	UserId uuid.UUID `json:"user_id" binding:"required"`
}

type DeleteBody struct {
	ApiKey string `json:"api_key" binding:"required"`
	UserId uuid.UUID `json:"user_id" binding:"required"`
}

type getInitHosterBody struct {
    ApiKey     string `json:"api_key" binding:"required"`
    ServerName string `json:"server_name" binding:"required"`
}

type HosterNow struct{
	Cpu int 
	Memory int
	MaxServer int
}

type hosterNows map[string]HosterNow
func (h hosterNows) Get(key string) (HosterNow, bool) {
	mu.RLock()
    data, ok := h[key]
	mu.RUnlock()
    return data, ok
}
func (h hosterNows) Update(key string, newData HosterNow) error{
    mu.Lock()
    defer mu.Unlock()
	
    if _, ok := h[key]; !ok {
        return fmt.Errorf("hoster '%s' not found", key)
    }

    h[key] = newData
	return nil
}

