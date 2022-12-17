package main

import (
	"fmt"
	"os"

	"github.com/cowsaymoe/GoDOS/cmd/httpFlood"
)

func main() {
	// check for command line arguments
	if len(os.Args) <= 1 {
		print("Usage: godos <attack type> [target] [options]")
		os.Exit(1)
	}

	fmt.Println("Hello, World!")

	// check for attack type
	if os.Args[1] == "http" {
		httpFlood.HTTPflood()
	} else {
		print("Invalid attack type")
		os.Exit(1)
	}
}
