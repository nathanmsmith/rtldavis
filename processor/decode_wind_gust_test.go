package processor

import (
	"testing"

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
			speed, intervalsAgo, directionSector, err := DecodeWindGust(createMessage(tt.packet))
			require.NoError(t, err)
			assert.Equal(t, tt.speed, speed)
			assert.Equal(t, tt.intervalsAgo, intervalsAgo)
			assert.Equal(t, tt.directionSector, directionSector)
		})
	}
}

func TestDecodeWindGustInvalidMessage(t *testing.T) {
	_, _, _, err := DecodeWindGust(createMessage([]byte{0x80, 0, 0, 4, 0x61, 0x30}))
	assert.Error(t, err)

	_, _, _, err = DecodeWindGust(createMessage([]byte{0x90, 0, 0, 4, 0x61}))
	assert.Error(t, err)
}
