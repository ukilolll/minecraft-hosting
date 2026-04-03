package pkg

import (
	"fmt"
	"log"
	"net"
	"strconv"
)

var (
	Ports []uint16
)

func mapEnvPorts(s string) []uint16 {
	var re []uint16
	const startPort = 25565
	max, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		log.Panic("can't convert env to int")
	}

	for i := 0; i < int(max); i++ {
		re = append(re, uint16(startPort+i))
	}
	return re
}

func isTCPPortFree(port uint16) bool {
	addr := fmt.Sprintf(":%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return false
	}
	ln.Close()
	return true
}

// รับ slice ของ ports และ pop port ที่ใช้งานแล้ว (TCP)
func PopUsedPorts(ports []uint16) ([]uint16, error) {
	result := make([]uint16, 0, len(ports))

	for _, p := range ports {
		if isTCPPortFree(p) {
			result = append(result, p) // ใช้ได้ → เก็บไว้
		}
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("no free ports available")
	}

	return result, nil
}



func PortHandler() {
	temp := mapEnvPorts(Env.MAX_SERVER)
	p, err := PopUsedPorts(temp)
	if err != nil {
		log.Panic(err)
	}
	Ports = p
	log.Println("available port",Ports)
}
