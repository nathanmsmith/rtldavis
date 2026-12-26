package processor

import (
	"encoding/json"
	"testing"
	"time"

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

func TestWeatherProcessorSupercapacitorAndBackupBattery(t *testing.T) {
	var wp WeatherProcessor
	supercapacitor := createMessage([]byte{0x20, 0x02, 0x9b, 0xba, 0x01, 0x8d, 0xe3, 0x21})
	supercapacitor.ReceivedAt = time.Date(2026, 1, 11, 19, 11, 8, 0, time.UTC)
	wp.handleMessage(supercapacitor)
	require.NotNil(t, wp.data.Supercapacitor)
	assert.Nil(t, wp.data.BackupBattery)

	// First sample with the low-battery flag set and the CRC recalculated.
	message := createMessage([]byte{0x38, 0x05, 0x9f, 0xfd, 0x03, 0x88, 0xf7, 0x38})
	message.ReceivedAt = time.Date(2026, 1, 11, 19, 11, 28, 0, time.UTC)
	wp.handleMessage(message)

	require.NotNil(t, wp.data.Wind)
	assert.Equal(t, int16(5), wp.data.Wind.Speed)
	assert.Equal(t, message.ReceivedAt, wp.data.Wind.ReceivedAt)

	payload, err := json.Marshal(wp.data)
	require.NoError(t, err)
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(payload, &fields))
	assert.NotContains(t, fields, "battery")
	assert.JSONEq(t, `{
		"voltage": 2.48,
		"backup_battery_low": false,
		"received_at": "2026-01-11T19:11:08Z",
		"raw_message": "20 02 9b ba 01 8d e3 21"
	}`, string(fields["supercapacitor"]))
	assert.JSONEq(t, `{
		"raw_counts": 1012,
		"is_low": true,
		"received_at": "2026-01-11T19:11:28Z",
		"raw_message": "38 05 9f fd 03 88 f7 38"
	}`, string(fields["backup_battery"]))

	wp.clearData()
	payload, err = json.Marshal(wp.data)
	require.NoError(t, err)
	assert.NotContains(t, string(payload), `"backup_battery"`)
}

func TestWeatherProcessorTruncatedBackupBattery(t *testing.T) {
	var wp WeatherProcessor
	wp.handleMessage(createMessage([]byte{0x30, 0, 0, 0xfd}))
	assert.Nil(t, wp.data.BackupBattery)
	assert.Nil(t, wp.data.Wind)
}
