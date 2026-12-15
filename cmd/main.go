// Pela is a command-line utility for communicating with an ArchipelagoMW server
package main

import (
	"fmt"

	"github.com/devnulljason/archipelago"
)

func main() {
	host := "archipelago.gg"
	port := 56836

	_, err := archipelago.Connect(host, port)
	if err != nil {
		fmt.Printf("error: %s", err)
	}
	// fmt.Printf("%+v\n", *roomInfo)
}
