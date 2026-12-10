package main

import (
	"fmt"
	"os"

	"github.com/jackpal/gateway"
)
func main() {
	gw, err := gateway.DiscoverGateway()
	if err != nil {
		fmt.Println("could not find your router:", err)
		os.Exit(1)
	}

	fmt.Println("pinGo")
	fmt.Println("router:", gw)
}