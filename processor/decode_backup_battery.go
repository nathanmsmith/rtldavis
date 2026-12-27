package processor

import (
	"errors"

	"github.com/nathanmsmith/rtldavis/protocol"
)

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
