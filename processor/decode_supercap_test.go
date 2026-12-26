package processor

import (
	"testing"

	"github.com/nathanmsmith/rtldavis/dsp"
	"github.com/nathanmsmith/rtldavis/protocol"
	"github.com/stretchr/testify/assert"
)

// TestBatteryLowFlagSet verifies that when bit 3 of byte 0 is set,
// the BatteryLow flag is correctly extracted and populated in BatteryDatum
func TestBatteryLowFlagSet(t *testing.T) {
	// Message byte 0 structure: [MessageType(4 bits)][BatteryLow(1 bit)][TransmitterID(3 bits)]
	// For supercap (type 0x02) with battery low = true and transmitter ID = 0:
	// Binary: 0010 1000 = 0x28
	//         ^^^^        Message type 0x02
	//              ^      Battery low bit set
	//               ^^^   Transmitter ID 0

	// protocol.NewMessage skips first 2 bytes, so pkt.Data[2] becomes m.Data[0]
	pkt := dsp.Packet{
		Idx: 0,
		Data: []byte{
			0x00, 0x00, // Skipped by NewMessage
			0x28,       // Message type 0x02, battery low=true, ID=0
			0x00,       // Wind speed
			0x00,       // Wind direction
			0xE1,       // Supercap voltage byte 3
			0x00,       // Supercap voltage byte 4
			0x00, 0x00, // Padding
		},
	}

	message := protocol.NewMessage(pkt)

	// Verify the battery low flag was extracted correctly
	assert.True(t, message.BatteryLow, "BatteryLow flag should be true")

	// Verify message type is supercap (0x02)
	assert.Equal(t, byte(0x02), GetMessageType(message))

	// Decode supercap voltage (should succeed)
	voltage, err := DecodeSupercap(message)
	assert.NoError(t, err)
	assert.Greater(t, voltage, float32(0.0), "Voltage should be positive")
}

// TestBatteryLowFlagNotSet verifies that when bit 3 of byte 0 is clear,
// the BatteryLow flag is false
func TestBatteryLowFlagNotSet(t *testing.T) {
	// For supercap (type 0x02) with battery low = false and transmitter ID = 0:
	// Binary: 0010 0000 = 0x20
	//         ^^^^        Message type 0x02
	//              ^      Battery low bit clear
	//               ^^^   Transmitter ID 0

	pkt := dsp.Packet{
		Idx: 0,
		Data: []byte{
			0x00, 0x00, // Skipped by NewMessage
			0x20,       // Message type 0x02, battery low=false, ID=0
			0x00,       // Wind speed
			0x00,       // Wind direction
			0xE1,       // Supercap voltage byte 3
			0x00,       // Supercap voltage byte 4
			0x00, 0x00, // Padding
		},
	}

	message := protocol.NewMessage(pkt)

	// Verify the battery low flag was extracted correctly
	assert.False(t, message.BatteryLow, "BatteryLow flag should be false")

	// Verify message type is supercap (0x02)
	assert.Equal(t, byte(0x02), GetMessageType(message))

	// Decode supercap voltage (should succeed)
	voltage, err := DecodeSupercap(message)
	assert.NoError(t, err)
	assert.Greater(t, voltage, float32(0.0), "Voltage should be positive")
}

func TestDecodeSupercap(t *testing.T) {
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
			message := protocol.Message{Packet: dsp.Packet{Data: tt.packet}}
			voltage, err := DecodeSupercap(message)

			assert.NoError(t, err)
			assert.Equal(t, tt.expected, voltage)
		})
	}
}

func TestDecodeSupercapNoSensor(t *testing.T) {
	for _, byte4 := range []byte{0xc0, 0xff} {
		packet := []byte{0x20, 0, 0, 0xff, byte4}
		message := protocol.Message{Packet: dsp.Packet{Data: packet}}
		voltage, err := DecodeSupercap(message)

		assert.EqualError(t, err, "no sensor", "byte 4 = 0x%02x", byte4)
		assert.Equal(t, float32(-1), voltage)
	}
}

func TestDecodeSupercapInvalidMessage(t *testing.T) {
	packet := []byte{0x70, 0, 0, 0xff, 0xc0}
	message := protocol.Message{Packet: dsp.Packet{Data: packet}}
	voltage, err := DecodeSupercap(message)

	assert.EqualError(t, err, "message does not have supercap")
	assert.Equal(t, float32(-1), voltage)
}
