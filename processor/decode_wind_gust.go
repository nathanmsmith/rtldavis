package processor

import (
	"errors"

	"github.com/nathanmsmith/rtldavis/protocol"
)

// DecodeWindGust returns the peak speed in mph over the last 200 packets,
// its age in 20-packet intervals, and its direction sector. See PACKET_ANALYSIS.md.
func DecodeWindGust(m protocol.Message) (speed int16, intervalsAgo, directionSector uint8, err error) {
	if len(m.Data) < 6 {
		return -1, 0, 0, errors.New("wind gust message is too short")
	}
	if GetMessageType(m) != 0x09 {
		return -1, 0, 0, errors.New("message does not have a wind gust")
	}

	speed = int16(m.Data[3])
	intervalsAgo = m.Data[5] >> 4
	directionSector = m.Data[5] & 0x0f
	return speed, intervalsAgo, directionSector, nil
}
