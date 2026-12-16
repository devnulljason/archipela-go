package archipelago

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"uuid"
)

// Connect authenticates a client with the Archipelago server.
type Connect struct {
	Password     string         `json:"password,omitempty"`
	Game         string         `json:"game,omitempty"`
	Name         string         `json:"name"`
	UUID         uuid.UUID      `json:"uuid"`
	Version      NetworkVersion `json:"version"`
	ItemHandling int            `json:"items_handling"`
	Tags         []string       `json:"tags"`
	SlotData     bool           `json:"slot_data"`
}

//nolint:godoclint // implementation of json/v2.MarshalerTo interface
func (c Connect) MarshalJSONTo(enc *jsontext.Encoder) error {
	type data Connect
	msg := struct {
		data

		Cmd string `json:"cmd"`
	}{
		Cmd:  "Connect",
		data: data(c),
	}
	return json.MarshalEncode(enc, msg)
}

//nolint:godoclint // implementation of Packet interface
func (Connect) Type() string {
	return "Connect"
}

// GetDataPackage requests data packages for the specified games from the Archipelago server.
// This command does not require client authentication.
type GetDataPackage struct {
	Games []string `json:"games"`
}

//nolint:godoclint // implementation of json/v2/MarshalerTo interface
func (gdp GetDataPackage) MarshalJSONTo(enc *jsontext.Encoder) error {
	type data GetDataPackage
	msg := struct {
		Cmd  string `json:"cmd"`
		Data data   `json:",embed"`
	}{
		Cmd:  "GetDataPackage",
		Data: data(gdp),
	}
	return json.MarshalEncode(enc, msg)
}

//nolint:godoclint // implementation of Packet interface
func (GetDataPackage) Type() string {
	return "GetDataPackage"
}
