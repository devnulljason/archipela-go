package archipelago

import (
	"encoding/json"
	"encoding/json/jsontext"
	"testing"
)

func TestGetDataPackage_AddsCmdFieldWhenMarshalingToJSON(t *testing.T) {
	gdp := GetDataPackage{Games: []string{"Archipelago"}}
	raw := jsontext.Value(`{
		"cmd": "GetDataPackage",
		"games": ["Archipelago"]
	}`)
	_ = raw.Canonicalize()
	want := raw.String()

	got, err := json.Marshal(gdp)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	if string(got) != want {
		t.Errorf("got %s, want %s", string(got), want)
	}
}
