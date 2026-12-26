package processor

import (
	"errors"

	"github.com/nathanmsmith/rtldavis/protocol"
)

// DecodeBackupBattery preserves the full 10-bit reading, including 0x3ff.
// The meaning of 0x3ff for type 3 is still uncertain. See PACKET_ANALYSIS.md.
func DecodeBackupBattery(m protocol.Message) (float32, error) {
	if GetMessageType(m) != 0x03 {
		return 0, errors.New("message does not have a backup battery reading")
	}

	raw := uint16(m.Data[3])<<2 | uint16(m.Data[4]>>6)
	if raw == 0x3FF {
		return -1, errors.New("no sensor")
	}

	return float32(raw) / 300.0, nil
}
