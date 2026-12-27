package processor

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDecodeSupercapacitor(t *testing.T) {
	tests := []struct {
		name     string
		packet   []byte
		expected float32
	}{
		// Raw packets from sample-log.txt. The logged voltages lost the top two bits.
		{name: "744 counts", packet: []byte{0x20, 0x02, 0x9b, 0xba, 0x01, 0x8d, 0xe3, 0x21}, expected: 2.48},
		{name: "743 counts", packet: []byte{0x20, 0x04, 0xb0, 0xb9, 0xc1, 0x85, 0xc9, 0xf9}, expected: 743.0 / 300},
		{name: "742 counts", packet: []byte{0x20, 0x03, 0x91, 0xb9, 0x81, 0x8a, 0x13, 0xf4}, expected: 742.0 / 300},

		// Example from PACKET_ANALYSIS.md.
		{name: "851 counts", packet: []byte{0x20, 0x00, 0xde, 0xd4, 0xc1, 0x85, 0x62, 0x4d}, expected: 851.0 / 300},

		{name: "zero with unused bits set", packet: []byte{0x20, 0, 0, 0, 0x3f}, expected: 0},
		{name: "one count", packet: []byte{0x20, 0, 0, 0, 0x40}, expected: 1.0 / 300},
		{name: "255 counts", packet: []byte{0x20, 0, 0, 0x3f, 0xc0}, expected: 0.85},
		{name: "256 counts", packet: []byte{0x20, 0, 0, 0x40, 0}, expected: 256.0 / 300},
		{name: "512 counts", packet: []byte{0x20, 0, 0, 0x80, 0}, expected: 512.0 / 300},
		{name: "768 counts", packet: []byte{0x20, 0, 0, 0xc0, 0}, expected: 2.56},
		{name: "1020 counts", packet: []byte{0x20, 0, 0, 0xff, 0x3f}, expected: 3.4},
		{name: "1021 counts", packet: []byte{0x20, 0, 0, 0xff, 0x7f}, expected: 1021.0 / 300},
		{name: "highest valid reading", packet: []byte{0x20, 0, 0, 0xff, 0xbf}, expected: 1022.0 / 300},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			voltage, err := DecodeSupercapacitor(createMessage(tt.packet))

			assert.NoError(t, err)
			assert.Equal(t, tt.expected, voltage)
		})
	}
}

func TestDecodeSupercapacitorNoSensor(t *testing.T) {
	for _, byte4 := range []byte{0xc0, 0xff} {
		message := createMessage([]byte{0x20, 0, 0, 0xff, byte4})
		voltage, err := DecodeSupercapacitor(message)

		assert.EqualError(t, err, "no sensor", "byte 4 = 0x%02x", byte4)
		assert.Equal(t, float32(-1), voltage)
	}
}

func TestDecodeSupercapacitorInvalidMessage(t *testing.T) {
	message := createMessage([]byte{0x70, 0, 0, 0xff, 0xc0})
	voltage, err := DecodeSupercapacitor(message)

	assert.EqualError(t, err, "message does not have a supercapacitor reading")
	assert.Equal(t, float32(-1), voltage)
}
