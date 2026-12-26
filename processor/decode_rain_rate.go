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

	// From Dekay (https://github.com/dekay/DavisRFM69/wiki/Message-Protocol):
	// > Bytes 3 and 4 contain the rain rate information. The rate is actually the time in seconds between rain bucket tips in the ISS.
	// > The rain rate is calculated from the bucket tip rate and the size of the bucket (0.01" of rain for units sold in North America).
	// > More information here: https://www.wxforum.net/index.php?topic=23652.msg230631#msg230631

	// https://github.com/dcbo/ISS-MQTT-Gateway
	// https://github.com/dcbo/ISS-MQTT-Gateway/blob/1ea7bab1e7c05f49519e7f18509698e05dc9ef04/src/main.cpp#L650 45 ⋮    │
	// https://www.carluccio.de/davis-vue-hacking-part-2/
	// https://github.com/dcbo/ISS-MQTT-Gateway/blob/1ea7bab1e7c05f49519e7f18509698e05dc9ef04/src/main.cpp#L659C1-L667C1

	// Widen before shifting to preserve both high bits of the 10-bit timer.
	// See PACKET_ANALYSIS.md for the timer layout and example packets.
	timer := uint16(m.Data[3]) | (uint16(m.Data[4]&0x30) << 4)
	switch timer {
	case 0x3FF:
		return 0, nil
	case 0:
		return -1, errors.New("rain tip interval is zero")
	}

	seconds := float32(timer)
	if m.Data[4]&0x40 == 0 {
		seconds /= 16
	}

	const inchesPerTip = 0.01
	return 3600 * inchesPerTip / seconds, nil
}
