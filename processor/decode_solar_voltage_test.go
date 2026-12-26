package processor

import (
	"testing"

	"github.com/nathanmsmith/rtldavis/dsp"
	"github.com/nathanmsmith/rtldavis/protocol"
	"github.com/stretchr/testify/assert"
)

func TestDecodeSolarVoltage(t *testing.T) {
	tests := []struct {
		name     string
		packet   []byte
		expected float32
	}{
		// Raw packets from sample-log.txt.
		{name: "23 counts", packet: []byte{0x70, 0x08, 0x9a, 0x05, 0xc1, 0x8e, 0x57, 0x56}, expected: 23.0 / 300},
		{name: "20 counts", packet: []byte{0x70, 0x03, 0xb4, 0x05, 0x01, 0x81, 0xc9, 0x06}, expected: 20.0 / 300},

		// Example from PACKET_ANALYSIS.md.
		{name: "779 counts", packet: []byte{0x70, 0x00, 0xf2, 0xc2, 0xc1, 0x8f, 0x3a, 0x2c}, expected: 779.0 / 300},

		{name: "zero with unused bits set", packet: []byte{0x70, 0, 0, 0, 0x3f}, expected: 0},
		{name: "one count", packet: []byte{0x70, 0, 0, 0, 0x40}, expected: 1.0 / 300},
		{name: "255 counts", packet: []byte{0x70, 0, 0, 0x3f, 0xc0}, expected: 0.85},
		{name: "256 counts", packet: []byte{0x70, 0, 0, 0x40, 0}, expected: 256.0 / 300},
		{name: "512 counts", packet: []byte{0x70, 0, 0, 0x80, 0}, expected: 512.0 / 300},
		{name: "768 counts", packet: []byte{0x70, 0, 0, 0xc0, 0}, expected: 2.56},
		{name: "1020 counts", packet: []byte{0x70, 0, 0, 0xff, 0x3f}, expected: 3.4},
		{name: "1021 counts", packet: []byte{0x70, 0, 0, 0xff, 0x7f}, expected: 1021.0 / 300},
		{name: "highest valid reading", packet: []byte{0x70, 0, 0, 0xff, 0xbf}, expected: 1022.0 / 300},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message := protocol.Message{Packet: dsp.Packet{Data: tt.packet}}
			voltage, err := DecodeSolarVoltage(message)

			assert.NoError(t, err)
			assert.Equal(t, tt.expected, voltage)
		})
	}
}

func TestDecodeSolarVoltageNoSensor(t *testing.T) {
	for _, byte4 := range []byte{0xc0, 0xff} {
		packet := []byte{0x70, 0, 0, 0xff, byte4}
		message := protocol.Message{Packet: dsp.Packet{Data: packet}}
		voltage, err := DecodeSolarVoltage(message)

		assert.EqualError(t, err, "no sensor", "byte 4 = 0x%02x", byte4)
		assert.Equal(t, float32(-1), voltage)
	}
}

func TestDecodeSolarVoltageInvalidMessage(t *testing.T) {
	packet := []byte{0x20, 0, 0, 0xff, 0xc0}
	message := protocol.Message{Packet: dsp.Packet{Data: packet}}
	voltage, err := DecodeSolarVoltage(message)

	assert.EqualError(t, err, "message does not have solar voltage reading")
	assert.Equal(t, float32(-1), voltage)
}
