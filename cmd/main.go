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

	pkts, err := client.Read()
	if err != nil {
		fmt.Println(err)
		return 1
	}
	info, ok := pkts[0].(archipelago.RoomInfo)
	if !ok {
		fmt.Println("encountered problem converting to RoomInfo")
		return 1
	}

	fmt.Println("Games in this room:")

	games := slices.Clone(info.Games)
	for _, g := range games {
		fmt.Printf("- %s\n", g)
	}

	fmt.Println()
	fmt.Println("Getting data package for Archipelago")

	msg := archipelago.GetDataPackage{
		Games: []string{"Archipelago"},
	}
	if err := client.Send(msg); err != nil {
		fmt.Println(err)
		return 1
	}

	pkts, err = client.Read()
	if err != nil {
		fmt.Println(err)
		return 1
	}
	data, ok := pkts[0].(archipelago.DataPackage)
	if !ok {
		fmt.Println("encountered problem converting to DataPackage")
		return 1
	}

	fmt.Printf("%+v\n", data)
	return 0
}
