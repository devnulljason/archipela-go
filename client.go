// Package archipelago implements the [Archipelago network protocol].
//
// [Archipelago network protocol]: https://github.com/ArchipelagoMW/Archipelago/blob/0.6.7/docs/network%20protocol.md
package archipelago

import (
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

type wsConnection interface {
	Close() error
	ReadMessage() (int, []byte, error)
	WriteMessage(int, []byte) error
}

// Client defines a websocket client for communicating with an ArchipelagoMW server.
type Client struct {
	conn wsConnection
}

// NewClient creates a new client for an Archipelago room on the provided port.
// See [ClientOption] for configurable settings.
// The Archipelago server sends a [RoomInfo] packet upon establishing a connection.
func NewClient(port int, options ...ClientOption) (*Client, error) {
	if port < 0 || port > 65535 {
		return nil, fmt.Errorf("port %d out of range", port)
	}

	var opts clientOptions
	for _, opt := range options {
		if err := opt(&opts); err != nil {
			return nil, err
		}
	}

	client := &Client{}

	host := "archipelago.gg"
	if opts.host != "" {
		host = opts.host
	}

	var addr string
	if opts.insecure {
		addr = fmt.Sprintf("ws://%s:%d", host, port)
	} else {
		addr = fmt.Sprintf("wss://%s:%d", host, port)
	}

	var d dialer
	if opts.dialer != nil {
		d = opts.dialer
	} else {
		d = websocket.DefaultDialer
	}

	conn, _, err := d.Dial(addr, nil)
	if err != nil {
		return nil, err
	}

	client.conn = conn

	return client, nil
}

// Close closes the websocket connection without sending or waiting for a close message.
func (c *Client) Close() error {
	return c.conn.Close()
}

// Read reads the messages received from the server.
// The messages are unmarshaled into concrete types before being returned.
func (c *Client) Read() ([]Packet, error) {
	type serverCmd struct {
		Cmd   string         `json:"cmd"`
		Value jsontext.Value `json:",embed"`
	}

	_, raw, err := c.conn.ReadMessage()
	if err != nil {
		return nil, err
	}

	var packets []serverCmd
	if err := json.Unmarshal(raw, &packets); err != nil {
		return nil, err
	}

	objs := make([]Packet, 0, len(packets))
	for _, p := range packets {
		switch p.Cmd {
		case "DataPackage":
			o := DataPackage{}
			if err := json.Unmarshal(p.Value, &o); err != nil {
				return nil, err
			}
			objs = append(objs, o)
		case "RoomInfo":
			o := RoomInfo{}
			if err := json.Unmarshal(p.Value, &o); err != nil {
				return nil, err
			}
			objs = append(objs, o)
		}
	}

	return objs, nil
}

// Send sends one or more messages to the Archipelago server.
func (c *Client) Send(packets ...Packet) error {
	msg, err := json.Marshal(packets)
	if err != nil {
		return err
	}

	return c.conn.WriteMessage(websocket.TextMessage, msg)
}

type clientOptions struct {
	host     string
	insecure bool
	dialer   dialer
}

// ClientOption is a configuration option for the Archipelago client.
// These options are passed as parameters to the [NewClient] function.
//
// Example:
//
//	// Connect to an Archipelago server at "example.com:8008"
//	client, err := NewClient(8008, WithHostname("example.com"))
type ClientOption func(option *clientOptions) error

// UseInsecure configures the client to use an unencrypted connection.
func UseInsecure() ClientOption {
	return func(opts *clientOptions) error {
		opts.insecure = true
		return nil
	}
}

// WithHostname allows changing the hostname for the Archipelago server.
// The default is "archipelago.gg".
func WithHostname(host string) ClientOption {
	return func(opts *clientOptions) error {
		if host == "" {
			return errors.New("must provide hostname")
		}
		opts.host = host
		return nil
	}
}

type dialer interface {
	Dial(string, http.Header) (*websocket.Conn, *http.Response, error)
}
