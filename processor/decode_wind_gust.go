package processor

import (
	"errors"

	"github.com/nathanmsmith/rtldavis/protocol"
)

// DecodeWindGust returns the peak wind speed in mph over the last 200 packets.
// Byte 5 gives the age in 20-packet intervals and the 4-bit direction sector
// of the peak. See PACKET_ANALYSIS.md.
func DecodeWindGust(m protocol.Message) (*WindGustDatum, error) {
	if len(m.Data) < 6 {
		return nil, errors.New("wind gust message is too short")
	}
	if GetMessageType(m) != 0x09 {
		return nil, errors.New("message does not have a wind gust")
	}

	return &WindGustDatum{
		Speed:           int16(m.Data[3]),
		IntervalsAgo:    m.Data[5] >> 4,
		DirectionSector: m.Data[5] & 0x0f,
		ReceivedAt:      m.ReceivedAt,
		RawMessage:      bytesToSpacedHex(m.Data),
	}, nil
}
