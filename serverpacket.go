package archipelago

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"math"
	"time"
)

// DataPackage is sent by the Archipelago server in response to a [GetDataPackage] message.
type DataPackage struct {
	Games map[string]GameData
}

func (_ DataPackage) Command() string {
	return "DataPackage"
}

//nolint:godoclint // implementation of UnmarshalerFrom interface
func (dp *DataPackage) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type pkg struct {
		Data struct {
			Games map[string]GameData `json:"games"`
		} `json:"data"`
	}

	var p pkg
	if err := json.UnmarshalDecode(dec, &p); err != nil {
		return err
	}

	dp.Games = maps.Clone(p.Data.Games)
	return nil
}

// GameData is metadata that allows the client to interact with the Archipelago server more easily.
// It contains mappings of item and location names to IDs,
// as well as a checksum that the client can use to determine if cached GameData is invalid.
type GameData struct {
	ItemNameToID     map[string]int `json:"item_name_to_id"`
	LocationNameToID map[string]int `json:"location_name_to_id"`
	Checksum         string         `json:"checksum"`
}

// NetworkVersion contains Archipelago version information.
type NetworkVersion struct {
	Major int `json:"major"`
	Minor int `json:"minor"`
	Build int `json:"build"`
}

// RoomInfo is sent by the Archipelago server when a client initiates a connection.
type RoomInfo struct {
	Version              NetworkVersion        `json:"version"`
	GeneratorVersion     NetworkVersion        `json:"generator_version"`
	Tags                 []string              `json:"tags"`
	Password             bool                  `json:"password"`
	Permissions          map[string]permission `json:"permissions"`
	HintCost             int                   `json:"hint_cost"`
	LocationCheckPoints  int                   `json:"location_check_points"`
	Games                []string              `json:"games"`
	DatapackageChecksums map[string]string     `json:"datapackage_checksums"`
	SeedName             string                `json:"seed_name"`
	Time                 FloatTime             `json:"time"`
}

func (_ RoomInfo) Command() string {
	return "RoomInfo"
}

// FloatTime is a wrapper around [time.Time] to facilitate unmarshaling
// the floating-point Unix timestamp from the Archipelago server.
type FloatTime struct {
	time.Time
}

//nolint:godoclint // implementation of UnmarshalerFrom interface
func (f *FloatTime) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	token, err := dec.ReadToken()
	if err != nil {
		return fmt.Errorf("error decoding timestamp: %w", err)
	}

	timestamp, err := token.Float()
	if err != nil {
		return fmt.Errorf("error parsing timestamp: %w", err)
	}

	int, frac := math.Modf(timestamp)
	sec := int64(int)
	// Python floating-point timestamps are only accurate to ~200 nsec
	nsec := int64(frac*1e7) * 100

	*f = FloatTime{time.Unix(sec, nsec)}

	return nil
}

type ServerMessage interface {
	Command() string
}

type permission int

const (
	// Disabled completely disables access.
	Disabled permission = 0
	// Enabled allows manual use any time.
	Enabled permission = 1
	// Goal allows manual use after goal completion.
	Goal permission = 2
	// Auto automatically triggers upon goal completion.
	// This only works for release and collect.
	Auto permission = 6
	// AutoEnabled allows manual use at any time,
	// and automatically triggers upon goal completion.
	AutoEnabled permission = 7
)
