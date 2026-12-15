// Package archipelago implements the [Archipelago network protocol].
//
// [Archipelago network protocol]: https://github.com/ArchipelagoMW/Archipelago/blob/0.6.7/docs/network%20protocol.md
package archipelago

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"

	"github.com/gorilla/websocket"
)

// Connect initiates a websocket connection to an Archipelago server
// and returns the RoomInfo packet that is sent in response.
func Connect(host string, port int) (info *RoomInfo, err error) {
	addr := url.URL{Scheme: "wss", Host: fmt.Sprintf("%s:%d", host, port)}

	conn, _, err := websocket.DefaultDialer.Dial(addr.String(), nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		err = errors.Join(err, conn.Close())
	}()

	_, msg, err := conn.ReadMessage()
	if err != nil {
		return nil, err
	}

	room := []RoomInfo{}
	if err := json.Unmarshal(msg, &room); err != nil {
		return nil, err
	}
	return &room[0], err
}
