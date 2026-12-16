package archipelago

import (
	"encoding/json/jsontext"
	"fmt"
	"math"
	"time"
)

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

// FloatTime is a wrapper around [time.Time] to facilitate unmarshaling
// the floating-point Unix timestamp from the Archipelago server.
type FloatTime struct {
	time.Time
}

//nolint:godoclint // implementation of json/v2/UnmarshalerFrom interface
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
