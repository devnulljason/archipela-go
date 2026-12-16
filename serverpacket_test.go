package archipelago

import (
	"encoding/json"
	"testing"
	"time"
)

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
