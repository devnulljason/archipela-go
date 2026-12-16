package archipelago

import "encoding/json/v2"

// Packet is implemented by all messages that can be sent to or received from an Archipelago server.
type Packet interface {
	json.MarshalerTo

	Type() string
}

// NetworkVersion contains Archipelago version information.
type NetworkVersion struct {
	Major int `json:"major"`
	Minor int `json:"minor"`
	Build int `json:"build"`
}
