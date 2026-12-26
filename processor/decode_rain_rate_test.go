package processor

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDecodeRainRate(t *testing.T) {
	tests := []struct {
		name     string
		packet   []byte
		expected float32
	}{
		{name: "dry in seconds", packet: []byte{0x50, 0, 0xec, 0xff, 0x71, 0x0c, 0x8e, 0xcb}, expected: 0},
		{name: "dry in sixteenths", packet: []byte{0x50, 0, 0, 0xff, 0x30}, expected: 0},

		{name: "minimum interval in seconds", packet: []byte{0x50, 0, 0, 0x01, 0x40}, expected: 1},
		{name: "255 seconds", packet: []byte{0x50, 0, 0, 0xff, 0x40}, expected: 255},
		{name: "256 seconds", packet: []byte{0x50, 0, 0, 0, 0x50}, expected: 256},
		{name: "511 seconds", packet: []byte{0x50, 6, 0x23, 0xff, 0x51, 0x0c, 0x22, 0xe2}, expected: 511},
		{name: "512 seconds", packet: []byte{0x50, 0, 0, 0, 0x60}, expected: 512},
		{name: "767 seconds", packet: []byte{0x50, 0, 0, 0xff, 0x60}, expected: 767},
		{name: "768 seconds", packet: []byte{0x50, 0, 0, 0, 0x70}, expected: 768},
		{name: "1022 seconds", packet: []byte{0x50, 0, 0, 0xfe, 0x70}, expected: 1022},

		{name: "minimum interval in sixteenths", packet: []byte{0x50, 0, 0, 0x01, 0x00}, expected: 0.0625},
		{name: "28.75 seconds", packet: []byte{0x50, 8, 0x25, 0xcc, 0x13, 2, 0xdc, 0x46}, expected: 28.75},
		{name: "maximum interval in sixteenths", packet: []byte{0x50, 0, 0, 0xfe, 0x30}, expected: 63.875},
		{name: "ignores unused bits in byte 4", packet: []byte{0x50, 0, 0, 0x01, 0xcf}, expected: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seconds, err := DecodeRainRate(createMessage(tt.packet))

			assert.NoError(t, err)
			assert.Equal(t, tt.expected, seconds)
		})
	}
}

func TestDecodeRainRateZeroIntervalInSeconds(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0, 0x40})

	_, err := DecodeRainRate(message)
	assert.Error(t, err)
}

func TestDecodeRainRateZeroIntervalInSixteenths(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0, 0})

	_, err := DecodeRainRate(message)
	assert.Error(t, err)
}

func TestDecodeRainRateInvalidMessage(t *testing.T) {
	message := createMessage([]byte{0xe0, 0, 0, 1, 0})

	_, err := DecodeRainRate(message)
	assert.Error(t, err)
}
