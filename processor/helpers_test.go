package processor

import (
	"github.com/nathanmsmith/rtldavis/dsp"
	"github.com/nathanmsmith/rtldavis/protocol"
)

func createMessage(data []byte) protocol.Message {
	// NewMessage skips the two preamble bytes before parsing the header.
	packet := dsp.Packet{Data: append([]byte{0, 0}, data...)}
	return protocol.NewMessage(packet)
}
