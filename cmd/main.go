// Pela is a command-line utility for communicating with an ArchipelagoMW server
package main

import (
	"fmt"
	"os"
	"slices"

	"github.com/devnulljason/archipelago"
)

func main() {
	os.Exit(run())
}

func run() int {
	port := 62362

	client, err := archipelago.NewClient(port)
	if err != nil {
		fmt.Println(err)
		return 1
	}
	defer func() {
		_ = client.Close()
	}()

	rooms, err := client.Read()
	if err != nil {
		fmt.Println(err)
		return 1
	}

	fmt.Println("Games in this room:")

	games := slices.Clone(rooms[0].Games)
	for _, g := range games {
		fmt.Printf("- %s\n", g)
	}

	return 0
}
