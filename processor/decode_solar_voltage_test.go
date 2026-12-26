package processor

import "testing"

func TestDecodeSolarVoltage(t *testing.T) {
	testDecodeVoltage(t, DecodeSolarVoltage,
		[]byte{0x70, 0x00, 0xF2, 0xC2, 0xC1, 0x8F, 0x3A, 0x2C},
		779, "message does not have solar voltage reading")
}
