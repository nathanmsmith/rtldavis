package processor

import (
	"testing"

	"github.com/nathanmsmith/rtldavis/protocol"
	"github.com/stretchr/testify/assert"
)

func TestDecodeRainRate(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want float64
	}{
		{"dry", []byte{0x50, 0, 0xec, 0xff, 0x71, 0x0c, 0x8e, 0xcb}, 0},
		{"511 seconds", []byte{0x50, 6, 0x23, 0xff, 0x51, 0x0c, 0x22, 0xe2}, 36.0 / 511},
		{"28.75 seconds", []byte{0x50, 8, 0x25, 0xcc, 0x13, 2, 0xdc, 0x46}, 36.0 / 28.75},
		{"255 seconds", []byte{0x50, 0, 0, 0xff, 0x40}, 36.0 / 255},
		{"256 seconds", []byte{0x50, 0, 0, 0, 0x50}, 36.0 / 256},
		{"767 seconds", []byte{0x50, 0, 0, 0xff, 0x60}, 36.0 / 767},
		{"1022 seconds", []byte{0x50, 0, 0, 0xfe, 0x70}, 36.0 / 1022},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var message protocol.Message
			message.Data = tt.data
			got, err := DecodeRainRate(message)
			assert.NoError(t, err)
			assert.InDelta(t, tt.want, got, 0.000001)
		})
	}
}

func TestDecodeRainRateRejectsInvalidTimersAndTypes(t *testing.T) {
	for _, data := range [][]byte{
		{0x50, 0, 0, 0, 0x40},
		{0x50, 0, 0, 0, 0},
		{0xe0, 0, 0, 1, 0},
	} {
		var message protocol.Message
		message.Data = data
		_, err := DecodeRainRate(message)
		assert.Error(t, err, "packet %x", data)
	}
}
