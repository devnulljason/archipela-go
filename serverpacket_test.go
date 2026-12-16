package archipelago

import (
	"encoding/json"
	"encoding/json/jsontext"
	"reflect"
	"testing"
	"time"
)

func TestDataPackage_UnmarshalsFromJSONCorrectly(t *testing.T) {
	raw := jsontext.Value(`
	{
		"cmd": "DataPackage",
		"data": {
			"games": {
				"Archipelago": {
					"item_name_to_id": {
						"Nothing": -1
					},
					"location_name_to_id": {
						"Cheat Console": -1,
						"Server": -2
					},
					"checksum": "ac9141e9ad0318df2fa27da5f20c50a842afeecb"
				}
			}
		}
	}`)
	_ = raw.Canonicalize()

	want := DataPackage{
		Games: map[string]GameData{
			"Archipelago": {
				ItemNameToID: map[string]int{"Nothing": -1},
				LocationNameToID: map[string]int{
					"Cheat Console": -1,
					"Server":        -2,
				},
				Checksum: "ac9141e9ad0318df2fa27da5f20c50a842afeecb",
			},
		},
	}
	got := DataPackage{}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("error unmarshaling: %s", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestFloatTime_ConvertsFloatToNanosWhenUnmarshalingFromJSON(t *testing.T) {
	raw := []byte("1790211071.2887022")
	want := time.Unix(1790211071, 288702200)
	got := FloatTime{}

	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("error unmarshaling: %s", err)
	}

	if !want.Equal(got.Time) {
		t.Errorf("got %s, want %s", got.Time, want)
	}
}
