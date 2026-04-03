package monitor

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	ws "github.com/gorilla/websocket"
	"github.com/ukilolll/hoster/pkg"
)



const(
	LOGGING category = "logging"
	EXEC category = "exec"
	STATS category = "stats"
	TIME category = "time"
	Coin category = "coin"
)

func sendFormatJson(conn *ws.Conn, mu *sync.Mutex, category category, msg any) error {
	mu.Lock()
	defer mu.Unlock()

	err := conn.WriteJSON(gin.H{
		"category": category,
		"msg":      msg,
	})
	//if  write a message after closed or broken WebSocket connection will error
	if err != nil {
		log.Println("Write error:", err.Error())
		return err
	}
	return nil
}

func runReader(stdReader io.ReadCloser, conn *ws.Conn, mu *sync.Mutex, category category,filter func(string)string) {
	reader := bufio.NewReader(stdReader)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			//if supprocess end
			if err == io.EOF {
				return
			}
			//if reader.close() error
			log.Println("Reader error:", err)
			return
		}
		if filter != nil{
			line = filter(line)
		}

		msg := strings.Replace(line, "\r\n", "", 1)
		if err := sendFormatJson(conn, mu, category, msg); err != nil {
			return
		}
	}
}
func runTickerReader(stdReader io.ReadCloser, conn *ws.Conn, mu *sync.Mutex,category category,t time.Duration,filter func(string)string){
	reader := bufio.NewReader(stdReader)
	ticker := time.NewTicker(t)
    defer ticker.Stop()

	for{
	select{
	case <-ticker.C:
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				return
			}
			log.Println("Reader error:", err)
			return
		}

		if filter != nil{
			line = filter(line)
		}
		if err := sendFormatJson(conn, mu, category, line); err != nil {
			return
		}
	}
	}
}


func doRequest(method, url string, body any, v any) error {
    b, err := json.Marshal(body)
    if err != nil {
        return err
    }

    req, err := http.NewRequest(method, url, bytes.NewReader(b))
    if err != nil {
        return err
    }

    req.Header.Set("Content-Type", "application/json")

    client := &http.Client{
        Timeout: 10 * time.Second,
    }

    res, err := client.Do(req)
    if err != nil {
        return err
    }
    defer res.Body.Close()

    responseBody, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if (res.StatusCode != 200 && res.StatusCode != 201 ){
		return fmt.Errorf("status:%v %v",res.StatusCode,string(responseBody))
	}


	if v == nil{
		return nil
	}

	err = json.Unmarshal(responseBody,v)
	if err != nil {
		return err
	}

    return nil
}

func readBoard(userId uuid.UUID , containerId uint , response any) error {
    body := readBoardBody{
        ApiKey: pkg.Env.API_KEY,
        UserId: userId,
		ContainerId: containerId,
    }

    url := pkg.Env.BOARD_DOMAIN + "/controlboard/board"
    return doRequest(http.MethodGet,url,body,response)
}

func readClientInfo(userId uuid.UUID , response any) error {
    body := readBody{
        ApiKey: pkg.Env.API_KEY,
        UserId: userId,
    }

    url := pkg.Env.BOARD_DOMAIN + "/controlboard/client"
    return doRequest(http.MethodGet,url,body,response)
}

func writeClientInfo(userId uuid.UUID, data ClientInfo) error {
    body := writeBody{
        ApiKey: pkg.Env.API_KEY,
        ClientInfo: data,
        UserId:     userId,
    }

    url := pkg.Env.BOARD_DOMAIN + "/controlboard/client"
    return doRequest(http.MethodPost, url , body ,nil)
}

func deleteClientInfo( userId uuid.UUID) error {
    body := deleteBody{
        ApiKey: pkg.Env.API_KEY,
        UserId: userId,
    }

    url :=pkg.Env.BOARD_DOMAIN + "/controlboard/client"
    return doRequest(http.MethodDelete, url, body,nil)
}

func InitUserAndContainerId() {
	body := map[string]any{
		"api_key":     pkg.Env.API_KEY,
		"server_name": pkg.Env.SERVER_NAME,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		log.Panic(err)
	}

	endpoint := pkg.Env.BOARD_DOMAIN + "/controlboard/GetUserAndContainerId"
	req, err := http.NewRequest(http.MethodGet, endpoint , bytes.NewBuffer(jsonBody))
	if err != nil {
		log.Panic(err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := http.Client{Timeout: 5 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		log.Panic(err)
	}
	defer resp.Body.Close()


	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		log.Panic(fmt.Errorf("server returned error: %v", string(data)))
	}


	var response struct {
		Data userAndContainerId `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		log.Panic(err)
	}


	log.Println("userAndContainerId: ",response.Data)
	UserAndContainerId = response.Data
}