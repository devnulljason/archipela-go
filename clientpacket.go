package archipelago

import (
	"encoding/json"
	"encoding/json/jsontext"
)

// GetDataPackage requests data packages for the specified games from the Archipelago server.
// This command does not require client authentication.
type GetDataPackage struct {
	Games []string `json:"games"`
}

//nolint:godoclint // implementation of json/v2/MarshalerTo interface
func (gdp GetDataPackage) MarshalJSONTo(enc *jsontext.Encoder) error {
	if err := enc.WriteToken(jsontext.BeginObject); err != nil {
		return err
	}

	if err := enc.WriteToken(jsontext.String("cmd")); err != nil {
		return err
	}
	if err := enc.WriteToken(jsontext.String("GetDataPackage")); err != nil {
		return err
	}

	if err := enc.WriteToken(jsontext.String("games")); err != nil {
		return err
	}
	games, err := json.Marshal(gdp.Games)
	if err != nil {
		return err
	}
	if err := enc.WriteValue(jsontext.Value(games)); err != nil {
		return err
	}

	return enc.WriteToken(jsontext.EndObject)
}
