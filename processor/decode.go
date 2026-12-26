/*
   This module decodes the binary data packets into weather messages.
   Every packet carries one byte for wind speed, one byte for wind
   direction, and one other sensor reading of 10 or more bits, labeled by
   a message identifier.

   The code is adapted from the weewx driver named weewx-rtldavis,
   written by Luc Heijst (also the author of the upstream fork of
   rtldavis):

   https://github.com/lheijst/weewx-rtldavis

   If a bug here is also present in the weewx-rtldavis reference code,
   it should be fixed in both places.  If it is only in this code,
   then it was introduced by me when translating from Python to Go.

   2023-12-19 M. Dickerson <pomonamikey@gmail.com>
*/

package processor

import (
	"github.com/nathanmsmith/rtldavis/protocol"
)

func GetMessageType(m protocol.Message) byte {
	return (m.Data[0] >> 4) & 0x0F
}

// Vue power messages use byte 3 and the two most significant bits of byte 4.
func powerCounts(m protocol.Message) uint16 {
	return uint16(m.Data[3])<<2 | uint16(m.Data[4]>>6)
}

// The Vue supercapacitor and solar panel use 300 counts per volt.
// Applying that scale to the backup battery is provisional. See PACKET_ANALYSIS.md.
func powerVoltage(raw uint16) float32 {
	return float32(raw) / 300.0
}
