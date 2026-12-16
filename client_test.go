package archipelago

import (
	"encoding/json/jsontext"
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name string
		want string
		opts []ClientOption
	}{
		{
			name: "uses Archipelago hostname and secure connection by default",
			want: "wss://archipelago.gg:24601",
		},
		{
			name: "allows changing hostname for server",
			want: "wss://example.com:24601",
			opts: []ClientOption{WithHostname("example.com")},
		},
		{
			name: "allows using insecure connection",
			want: "ws://archipelago.gg:24601",
			opts: []ClientOption{UseInsecure()},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dialer := &fakeDialer{}
			opts := tt.opts
			opts = append(opts, withDialer(dialer))

			if _, err := NewClient(24601, opts...); err != nil {
				t.Fatalf("got unexpected error: %s", err)
			}

			if dialer.address != tt.want {
				t.Errorf("got %q, want %q", dialer.address, tt.want)
			}
		})
	}

	t.Run("disallows ports out of range", func(t *testing.T) {
		testPorts := []int{-1, 65536}
		errFmt := "port %d out of range"

		for _, p := range testPorts {
			want := fmt.Sprintf(errFmt, p)
			if _, err := NewClient(p); err != nil {
				if err.Error() != want {
					t.Errorf("got error %q, want %q", err, want)
				}
			} else {
				t.Errorf("did not receive expected error for port %d", p)
			}
		}
	})

	t.Run("disallows empty hostname", func(t *testing.T) {
		want := "must provide hostname"

		if _, err := NewClient(24601, WithHostname("")); err != nil {
			if err.Error() != want {
				t.Errorf("got error %q, want %q", err, want)
			}
		} else {
			t.Errorf("did not receive expected error for empty hostname")
		}
	})
}

func TestReadReturnsARoomInfoPacket(t *testing.T) {
	want := RoomInfo{
		Password:         false,
		Games:            []string{"Archipelago"},
		Tags:             []string{"AP", "WebHost"},
		Version:          NetworkVersion{0, 6, 7},
		GeneratorVersion: NetworkVersion{0, 6, 7},
		Permissions: map[string]permission{
			"release":   AutoEnabled,
			"remaining": Goal,
			"collect":   Enabled,
		},
		HintCost:            30,
		LocationCheckPoints: 1,
		DatapackageChecksums: map[string]string{
			"Archipelago": "ac9141e9ad0318df2fa27da5f20c50a842afeecb",
		},
		SeedName: "83353347295836478478",
		Time:     FloatTime{time.Unix(1790211071, 288702200)},
	}

	data := fmt.Sprintf("[%s]", roomInfo())
	client := Client{
		conn: &fakeConn{serverMessage: []byte(data)},
	}
	got, _ := client.Read()

	if len(got) != 1 {
		t.Errorf("slice length mismatch: got %d, want 1", len(got))
	}

	if !reflect.DeepEqual(got[0], want) {
		t.Errorf("got %+v, want %+v", got[0], want)
	}
}

func TestReadReturnsADataPackagePacket(t *testing.T) {
	want := DataPackage{
		Games: map[string]GameData{
			"Archipelago": {
				ItemNameToID: map[string]int{
					"Nothing": -1,
				},
				LocationNameToID: map[string]int{
					"Cheat Console": -1,
					"Server":        -2,
				},
				Checksum: "ac9141e9ad0318df2fa27da5f20c50a842afeecb",
			},
		},
	}

	data := fmt.Sprintf("[%s]", dataPackage())
	client := Client{
		conn: &fakeConn{serverMessage: []byte(data)},
	}
	got, _ := client.Read()

	if len(got) != 1 {
		t.Errorf("slice length mismatch: got %d, want 1", len(got))
	}

	if !reflect.DeepEqual(got[0], want) {
		t.Errorf("got %+v, want %+v", got[0], want)
	}
}

func TestSendSendsASinglePacket(t *testing.T) {
	want := `[{"cmd":"GetDataPackage","games":["Archipelago"]}]`
	pkt := GetDataPackage{
		Games: []string{"Archipelago"},
	}

	fake := &fakeConn{}
	client := Client{
		conn: fake,
	}
	_ = client.Send(pkt)
	got := string(fake.clientMessage)

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

type fakeConn struct {
	clientMessage, serverMessage []byte
}

func (f *fakeConn) Close() error {
	return nil
}

func (f *fakeConn) ReadMessage() (int, []byte, error) {
	return len(f.serverMessage), f.serverMessage, nil
}

func (f *fakeConn) WriteMessage(_ int, msg []byte) error {
	f.clientMessage = msg
	return nil
}

type fakeDialer struct {
	address string
}

func (f *fakeDialer) Dial(addr string, header http.Header) (*websocket.Conn, *http.Response, error) {
	f.address = addr
	return &websocket.Conn{}, nil, nil
}

func withDialer(d dialer) ClientOption {
	return func(opts *clientOptions) error {
		opts.dialer = d
		return nil
	}
}

func dataPackage() []byte {
	raw := jsontext.Value(`{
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
	return raw
}

func roomInfo() []byte {
	raw := jsontext.Value(`{
    "cmd": "RoomInfo",
    "password": false,
    "games": [
        "Archipelago"
    ],
    "tags": [
        "AP",
        "WebHost"
    ],
    "version": {
        "major": 0,
        "minor": 6,
        "build": 7,
        "class": "Version"
    },
    "generator_version": {
        "major": 0,
        "minor": 6,
        "build": 7,
        "class": "Version"
    },
    "permissions": {
        "release": 7,
        "remaining": 2,
        "collect": 1
    },
    "hint_cost": 30,
    "location_check_points": 1,
    "datapackage_checksums": {
        "Archipelago": "ac9141e9ad0318df2fa27da5f20c50a842afeecb"
    },
    "seed_name": "83353347295836478478",
    "time": 1790211071.2887022
}`)
	_ = raw.Canonicalize()
	return raw
}
