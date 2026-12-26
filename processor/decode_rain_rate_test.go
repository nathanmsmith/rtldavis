package processor

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDecodeRainRateDry(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0xec, 0xff, 0x71, 0x0c, 0x8e, 0xcb})

	rate, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Zero(t, rate)
}

func TestDecodeRainRate511Seconds(t *testing.T) {
	message := createMessage([]byte{0x50, 6, 0x23, 0xff, 0x51, 0x0c, 0x22, 0xe2})

	rate, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(0.01*3600/511), rate)
}

func TestDecodeRainRate28Point75Seconds(t *testing.T) {
	message := createMessage([]byte{0x50, 8, 0x25, 0xcc, 0x13, 2, 0xdc, 0x46})

	rate, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(0.01*3600/28.75), rate)
}

func TestDecodeRainRate255Seconds(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0xff, 0x40})

	rate, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(0.01*3600/255), rate)
}

func TestDecodeRainRate256Seconds(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0, 0x50})

	rate, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(0.01*3600/256), rate)
}

func TestDecodeRainRate767Seconds(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0xff, 0x60})

	rate, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(0.01*3600/767), rate)
}

func TestDecodeRainRate1022Seconds(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0xfe, 0x70})

	rate, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(0.01*3600/1022), rate)
}

func TestDecodeRainRateZeroIntervalInSeconds(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0, 0x40})

	_, err := DecodeRainRate(message)
	assert.Error(t, err)
}

func TestDecodeRainRateZeroIntervalInSixteenths(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0, 0})

	_, err := DecodeRainRate(message)
	assert.Error(t, err)
}

func TestDecodeRainRateInvalidMessage(t *testing.T) {
	message := createMessage([]byte{0xe0, 0, 0, 1, 0})

	_, err := DecodeRainRate(message)
	assert.Error(t, err)
}
