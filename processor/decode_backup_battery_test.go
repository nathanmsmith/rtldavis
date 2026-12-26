package processor

import (
	"testing"

	"github.com/nathanmsmith/rtldavis/protocol"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecodeBackupBattery(t *testing.T) {
	tests := []struct {
		name   string
		packet []byte
		counts uint16
	}{
		{"sample-log.txt 19:11:28", []byte{0x30, 0x05, 0x9f, 0xfd, 0x03, 0x88, 0xfa, 0x7a}, 1012},
		{"sample-log.txt 19:12:19", []byte{0x30, 0x02, 0xa7, 0xfd, 0x01, 0x8c, 0x12, 0x62}, 1012},
		{"packet analysis", []byte{0x30, 0x00, 0xec, 0xfd, 0x01, 0x89, 0x76, 0xc7}, 1012},
		{"unused bits", []byte{0x30, 0, 0, 0, 0x3f}, 0},
		{"one count", []byte{0x30, 0, 0, 0, 0x40}, 1},
		{"low flag and transmitter ID", []byte{0x3f, 0, 0, 0x80, 0xbf}, 514},
		// Bytes 3 and 4 from davis-vue-rfm95/logs/afc-first-contact.log.
		{"all ten bits set", []byte{0x33, 0, 0, 0xff, 0xc3}, 1023},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			counts, err := DecodeBackupBattery(createMessage(tt.packet))
			require.NoError(t, err)
			assert.Equal(t, tt.counts, counts)
		})
	}
}

func TestDecodeBackupBatteryInvalidMessage(t *testing.T) {
	for _, message := range []protocol.Message{
		{},
		createMessage([]byte{0x30, 0, 0, 0xfd}),
		createMessage([]byte{0x20, 0, 0, 0xfd, 1}),
		createMessage([]byte{0x70, 0, 0, 0xfd, 1}),
	} {
		_, err := DecodeBackupBattery(message)
		assert.Error(t, err)
	}
}
