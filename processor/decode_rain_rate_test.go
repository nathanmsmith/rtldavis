package processor

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDecodeRainRateDry(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0xec, 0xff, 0x71, 0x0c, 0x8e, 0xcb})

	seconds, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Zero(t, seconds)
}

func TestDecodeRainRate511Seconds(t *testing.T) {
	message := createMessage([]byte{0x50, 6, 0x23, 0xff, 0x51, 0x0c, 0x22, 0xe2})

	seconds, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(511), seconds)
}

func TestDecodeRainRate28Point75Seconds(t *testing.T) {
	message := createMessage([]byte{0x50, 8, 0x25, 0xcc, 0x13, 2, 0xdc, 0x46})

	seconds, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(28.75), seconds)
}

func TestDecodeRainRate255Seconds(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0xff, 0x40})

	seconds, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(255), seconds)
}

func TestDecodeRainRate256Seconds(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0, 0x50})

	seconds, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(256), seconds)
}

func TestDecodeRainRate767Seconds(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0xff, 0x60})

	seconds, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(767), seconds)
}

func TestDecodeRainRate1022Seconds(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0xfe, 0x70})

	seconds, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(1022), seconds)
}

func TestDecodeRainRateDryInSixteenths(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0xff, 0x30})

	seconds, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Zero(t, seconds)
}

func TestDecodeRainRateMinimumIntervalInSixteenths(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0x01, 0x00})

	seconds, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(0.0625), seconds)
}

func TestDecodeRainRateMinimumIntervalInSeconds(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0x01, 0x40})

	seconds, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(1), seconds)
}

func TestDecodeRainRateMaximumIntervalInSixteenths(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0xfe, 0x30})

	seconds, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(63.875), seconds)
}

func TestDecodeRainRate512Seconds(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0, 0x60})

	seconds, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(512), seconds)
}

func TestDecodeRainRate768Seconds(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0, 0x70})

	seconds, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(768), seconds)
}

func TestDecodeRainRateIgnoresUnusedBitsInByte4(t *testing.T) {
	message := createMessage([]byte{0x50, 0, 0, 0x01, 0xcf})

	seconds, err := DecodeRainRate(message)
	assert.NoError(t, err)
	assert.Equal(t, float32(1), seconds)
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
