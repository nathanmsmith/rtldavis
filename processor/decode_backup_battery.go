package processor

import (
	"errors"

	"github.com/nathanmsmith/rtldavis/protocol"
)

// DecodeBackupBattery returns the Vue's probable backup battery reading in
// raw counts. The voltage scale and meaning of 0x3ff are unknown for type 3.
// See PACKET_ANALYSIS.md.
func DecodeBackupBattery(m protocol.Message) (uint16, error) {
	if len(m.Data) < 5 {
		return 0, errors.New("backup battery message is too short")
	}
	if GetMessageType(m) != 0x03 {
		return 0, errors.New("message does not have a backup battery reading")
	}

	return powerCounts(m), nil
}
