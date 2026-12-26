package processor

import (
	"errors"
	"log/slog"

	"github.com/nathanmsmith/rtldavis/protocol"
)

// DecodeRainRate returns inches per hour for a North American 0.01-inch spoon.
func DecodeRainRate(m protocol.Message) (float32, error) {
	slog.Info("Rain rate reading received", "raw_byte_data", bytesToSpacedHex(m.Data))
	if GetMessageType(m) != 0x05 {
		return -1, errors.New("message does not have rain rate")
	}

	// Example:
	// 50 08 25 cc 13 02 dc 46
	// * Byte 3 supplies the low 8 bits of the time between tips
	// * Byte 4, bit 6 specifies the resolution of the time (0 = 1/16s, 1 = 1s)
	// * Byte 4, bits 5 and 4 supply the high 2 bits of the time between tips
	// Byte 3:  T T T T T T T T
	// Byte 4:  ? R T T ? ? ? ?

	rawRainRate := (uint16(m.Data[4]&0x30) << 4) | uint16(m.Data[3])
	switch rawRainRate {
	case 0x3FF:
		return 0, nil
	case 0:
		return -1, errors.New("rain tip interval is zero")
	}

	seconds := float32(rawRainRate)
	if m.Data[4]&0x40 == 0 {
		seconds /= 16
	}

	const inchesPerTip = 0.01
	return 3600 * inchesPerTip / seconds, nil
}
