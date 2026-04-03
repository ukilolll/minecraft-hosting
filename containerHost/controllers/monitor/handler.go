package monitor

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ukilolll/hoster/pkg"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	ws "github.com/gorilla/websocket"
)

var (
	upgrader = &ws.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}
	writeMu sync.Mutex

	UserAndContainerId = make(userAndContainerId)
)

func ContainorMonitor() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		// Upgrade before check body
		conId64, err := strconv.ParseUint(ctx.GetString("conId"), 10, 64)
		if err != nil {
			return err
		}
		conId := uint(conId64)
		
		userId, err := uuid.Parse(ctx.GetString("userId"))
		if err != nil {
			return err
		}

		if !UserAndContainerId.IsConAuthorize(userId, conId) {
			return pkg.NewHttpError(403, "don't have permission for this container")
		}

		var ReadBoardResp readBoardResp
		err = readBoard(userId, conId ,&ReadBoardResp)
		log.Println("ReadBoardResp:",ReadBoardResp)
		if err != nil {
			return err
		}

		err = writeClientInfo(userId, ClientInfo{
			ContainerId: conId,
		})
		if err != nil {
			return err
		}

		serverName := fmt.Sprintf("server-%v", conId)
		cmdLogs := exec.Command("docker", "logs", "-f", "--tail", "30", serverName)
		stdoutLog, _ := cmdLogs.StdoutPipe()
		if err := cmdLogs.Start(); err != nil {
			return err
		}

		cmdExec := exec.Command("docker", "exec", "-i", serverName, "rcon-cli")
		stdinExec, _ := cmdExec.StdinPipe()
		stdoutExec, _ := cmdExec.StdoutPipe()
		if err := cmdExec.Start(); err != nil {
			return err
		}

		cmdStat := exec.Command("docker", "stats", serverName, "--format", `{{ json . }}`)
		stdoutStat, _ := cmdStat.StdoutPipe()
		if err := cmdStat.Start(); err != nil {
			return err
		}

		conn, err := upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
		if err != nil {
			return err
		}
		defer conn.Close()


		sendFormatJson(conn, &writeMu, TIME, ReadBoardResp.Paytime)
		go runReader(stdoutLog, conn, &writeMu, LOGGING, nil)
		go runReader(stdoutExec, conn, &writeMu, LOGGING, nil)
		go runTickerReader(stdoutStat, conn, &writeMu, STATS, 2*time.Second, func(s string) string {
			var body LogsJsonBody
			line := strings.Replace(s, "\u001b[2J\u001b[H", "", 1)
			line = strings.Replace(line, "\r\n", "", 1)
			if err := json.NewDecoder(strings.NewReader(line)).Decode(&body); err != nil {
				log.Println("JSON decode error:", err)
				return ""
			}

			buf := new(strings.Builder)
			if err := json.NewEncoder(buf).Encode(body); err != nil {
				log.Println("JSON encode error:", err)
				return ""
			}
			return buf.String()
		})
		// go timeTicker(conn, &writeMu,userId)

		for {
			var data execJsonBody
			err := conn.ReadJSON(&data)
			log.Println(data)
			//if client close end connection
			if ws.IsCloseError(err, ws.CloseNormalClosure, ws.CloseGoingAway) || ws.IsUnexpectedCloseError(err) {
				log.Println("WebSocket closed by client:", err)

				err := deleteClientInfo(userId)
				if err != nil {
					return err
				}

				return nil
			}
			//if invalid json format continue next connection
			if err != nil {
				continue
			}
			//
			if data.Category == EXEC {
				io.WriteString(stdinExec, data.Msg+"\n") //must end with '\n'
			}
		}

	})
}

func StartServer() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		containerId := ctx.GetString("conId")

		cmd := exec.Command("docker", "start", fmt.Sprintf("server-%v", containerId))
		data, err := cmd.CombinedOutput()
		log.Println(string(data))
		if err != nil {
			return fmt.Errorf("start failed: %v - output: %s", err, string(data))
		}

		ctx.JSON(http.StatusOK, gin.H{
			"message": "start success",
		})
		return nil
	})
}

func StopServer() gin.HandlerFunc {
	return pkg.NewHandler(func(ctx *gin.Context) error {
		containerId := ctx.GetString("conId")

		cmd := exec.Command("docker", "stop", fmt.Sprintf("server-%v", containerId))
		data, err := cmd.CombinedOutput()
		cmd.Wait()
		log.Println(string(data))
		if err != nil {
			return pkg.HttpError{Code: 500, Msg: fmt.Sprintf("stop failed: %v - output: %s", err, string(data))}
		}

		ctx.JSON(http.StatusOK, gin.H{
			"message": "stop success",
		})
		return nil
	})
}
