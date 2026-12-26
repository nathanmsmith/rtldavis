package processor

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBatteryLowFlag(t *testing.T) {
	// The header contains a 4-bit message type, the low battery flag, and a 3-bit transmitter ID.
	for messageType := range byte(16) {
		for id := range byte(8) {
			for _, low := range []bool{false, true} {
				header := messageType<<4 | id
				if low {
					header |= 0x08
				}

				t.Run(fmt.Sprintf("header_0x%02x", header), func(t *testing.T) {
					message := createMessage([]byte{header})

					assert.Equal(t, low, message.BatteryLow)
					assert.Equal(t, messageType, GetMessageType(message))
					assert.Equal(t, id, message.ID)
				})
			}
		}
	}
}
