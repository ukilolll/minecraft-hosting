package monitor

import (
	"sync"

	"github.com/google/uuid"
	ws "github.com/gorilla/websocket"
)
type category string

type execJsonBody struct {
	Category category `json:"category" binding:"required"`
	Msg      string `json:"msg" binding:"required"`
}

type LogsJsonBody struct{
	CPUPerc string `json:"CPUPerc" binding:"required"`
	MemUsage string `json:"MemUsage" binding:"required"`
}

type socket struct {
	Mu sync.Mutex
	Conn *ws.Conn
}



type userAndContainerId map[uuid.UUID][]uint
func (m userAndContainerId) Add(userID uuid.UUID, containerID uint) {
    m[userID] = append(m[userID], containerID)
}
func (m userAndContainerId) Delete(userID uuid.UUID, containerID uint){
    ids, ok := m[userID]
    if !ok {
        return // user not found
    }

    // find and remove the containerID
    for i, id := range ids {
        if id == containerID {
            m[userID] = append(ids[:i], ids[i+1:]...)
            break
        }
    }

    // delete comtainer and file in folder
    if len(m[userID]) == 0 {
        delete(m, userID)
    }
    
}


func (m userAndContainerId) IsConAuthorize(userID uuid.UUID, containerID uint) bool {
    ids, ok := m[userID]
    if !ok {
        return false
    }

    for _, id := range ids {
        if id == containerID {
            return true
        }
    }

    return false
}

type ClientInfo struct{
	ContainerId uint `json:"container_id" binding:"required"`
}
type readBoardBody struct{
	ApiKey string `json:"api_key" binding:"required"`
	UserId uuid.UUID `json:"user_id" binding:"required"`
	ContainerId uint `json:"container_id" binding:"required"`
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

type deleteBody struct {
	ApiKey string `json:"api_key" binding:"required"`
	UserId uuid.UUID `json:"user_id" binding:"required"`
}

type readBoardResp struct{
	Paytime string `json:"paytime" binding:"required"`
}
