package processor

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecodeWindGust(t *testing.T) {
	tests := []struct {
		name            string
		packet          []byte
		speed           int16
		intervalsAgo    uint8
		directionSector uint8
	}{
		{"packet analysis example", []byte{0x90, 0x00, 0xec, 0x04, 0x61, 0x30, 0xd7, 0xf4}, 4, 3, 0},
		{"sample log", []byte{0x90, 0x03, 0x8e, 0x0a, 0x61, 0x8a, 0x90, 0x0c}, 10, 8, 10},
		{"oldest interval", []byte{0x90, 0x04, 0xb3, 0x0a, 0xc3, 0x9a, 0x8b, 0x9a}, 10, 9, 10},
		{"calm", []byte{0x90, 0, 0, 0, 0, 0}, 0, 0, 0},
		{"current interval with header flags", []byte{0x9f, 2, 0, 0x80, 0xff, 0x0f}, 128, 0, 15},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gust, err := DecodeWindGust(createMessage(tt.packet))
			require.NoError(t, err)
			assert.Equal(t, tt.speed, gust.Speed)
			assert.Equal(t, tt.intervalsAgo, gust.IntervalsAgo)
			assert.Equal(t, tt.directionSector, gust.DirectionSector)
		})
	}
}

func TestDecodeWindGustInvalidMessage(t *testing.T) {
	_, err := DecodeWindGust(createMessage([]byte{0x80, 0, 0, 4, 0x61, 0x30}))
	assert.Error(t, err)

	_, err = DecodeWindGust(createMessage([]byte{0x90, 0, 0, 4, 0x61}))
	assert.Error(t, err)
}

func TestWeatherProcessorCollectsWindGust(t *testing.T) {
	var wp WeatherProcessor
	message := createMessage([]byte{0x90, 0x03, 0x8e, 0x0a, 0x61, 0x8a, 0x90, 0x0c})
	message.ReceivedAt = time.Unix(0, 0).UTC()
	wp.handleMessage(message)

	assert.Equal(t, &WindDatum{
		Speed:      3,
		Direction:  200,
		ReceivedAt: message.ReceivedAt,
		RawMessage: "90 03 8e 0a 61 8a 90 0c",
	}, wp.data.Wind)

	// A later temperature packet updates current wind but must preserve the gust.
	wp.handleMessage(createMessage([]byte{0x80, 1, 7, 0x20, 0xe9, 5, 0x53, 0x15}))
	assert.Equal(t, int16(1), wp.data.Wind.Speed)
	payload, err := json.Marshal(wp.data)
	require.NoError(t, err)
	var readings map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(payload, &readings))
	assert.JSONEq(t, `{
		"speed": 10,
		"intervals_ago": 8,
		"direction_sector": 10,
		"received_at": "1970-01-01T00:00:00Z",
		"raw_message": "90 03 8e 0a 61 8a 90 0c"
	}`, string(readings["wind_gust"]))
}
