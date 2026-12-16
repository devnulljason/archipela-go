// Package archipelago implements the [Archipelago network protocol].
//
// [Archipelago network protocol]: https://github.com/ArchipelagoMW/Archipelago/blob/0.6.7/docs/network%20protocol.md
package archipelago

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/gorilla/websocket"
)

type wsConnection interface {
	Close() error
	ReadMessage() (int, []byte, error)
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

	addr, err := url.Parse(fmt.Sprintf("wss://%s:%d", host, port))
	if err != nil {
		return nil, err
	}
	if opts.insecure {
		addr.Scheme = "ws"
	}

	var d dialer
	if opts.dialer != nil {
		d = opts.dialer
	} else {
		d = websocket.DefaultDialer
	}

	conn, _, err := d.Dial(addr.String(), nil)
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
func (c *Client) Read() ([]RoomInfo, error) {
	var pkts []RoomInfo

	_, msg, err := c.conn.ReadMessage()
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(msg, &pkts); err != nil {
		return nil, err
	}

	return pkts, nil
}

// Send sends one or more [ClientPacket]s to the Archipelago server.
func (c *Client) Send(packets ...GetDataPackage) error {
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

//nolint:godoclint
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
