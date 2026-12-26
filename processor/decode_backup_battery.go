package processor

import (
	"errors"

	"github.com/nathanmsmith/rtldavis/protocol"
)

// DecodeBackupBattery preserves the full 10-bit reading, including 0x3ff.
// The meaning of 0x3ff for type 3 is still uncertain. See PACKET_ANALYSIS.md.
func DecodeBackupBattery(m protocol.Message) (uint16, error) {
	if len(m.Data) < 5 {
		return 0, errors.New("backup battery message is too short")
	}
	if GetMessageType(m) != 0x03 {
		return 0, errors.New("message does not have a backup battery reading")
	}

	return uint16(m.Data[3])<<2 | uint16(m.Data[4]>>6), nil
}
