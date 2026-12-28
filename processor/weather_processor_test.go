package processor

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWeatherProcessorHasSomeDataFields(t *testing.T) {
	tests := []struct {
		name string
		data WeatherDatum
		want bool
	}{
		{"empty", WeatherDatum{}, false},
		{"timestamp only", WeatherDatum{SentAt: time.Now()}, false},
		{"temperature", WeatherDatum{Temperature: &TemperatureDatum{}}, true},
		{"wind", WeatherDatum{Wind: &WindDatum{}}, true},
		{"wind gust", WeatherDatum{WindGust: &WindGustDatum{}}, true},
		{"rain rate", WeatherDatum{RainRate: &RainRateDatum{}}, true},
		{"rainfall", WeatherDatum{Rainfall: &RainfallDatum{}}, true},
		{"humidity", WeatherDatum{Humidity: &HumidityDatum{}}, true},
		{"supercapacitor", WeatherDatum{Supercapacitor: &SupercapacitorDatum{}}, true},
		{"backup battery", WeatherDatum{BackupBattery: &BackupBatteryDatum{}}, true},
		{"solar", WeatherDatum{Solar: &SolarDatum{}}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wp := WeatherProcessor{data: tt.data}
			assert.Equal(t, tt.want, wp.hasSomeDataFields())
		})
	}
}

// Serve one response per expected upload and capture the JSON sent by the processor.
func newWeatherTestServer(t *testing.T, statuses ...int) (*httptest.Server, <-chan WeatherDatum) {
	uploads := make(chan WeatherDatum, len(statuses))
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := int(requests.Add(1)) - 1
		if i >= len(statuses) {
			t.Error("unexpected extra weather upload")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "test-key", r.Header.Get("X-API-Key"))

		var data WeatherDatum
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		uploads <- data
		w.WriteHeader(statuses[i])
	}))
	t.Cleanup(server.Close)
	return server, uploads
}

func TestWeatherProcessorPeriodicUploadWithoutTemperature(t *testing.T) {
	server, uploads := newWeatherTestServer(t, http.StatusCreated)
	wp := NewWeatherProcessor(server.URL, "test-key", 10*time.Millisecond, 1)
	defer wp.Stop()
	message := createMessage([]byte{0x50, 8, 0x25, 0xcc, 0x13, 2, 0xdc, 0x46})
	wp.AddMessage(message)

	select {
	case data := <-uploads:
		assert.Nil(t, data.Temperature)
		assert.False(t, data.SentAt.IsZero())
		require.NotNil(t, data.RainRate)
		assert.Equal(t, float32(28.75), data.RainRate.SecondsBetweenTips)
		assert.True(t, message.ReceivedAt.Equal(data.RainRate.ReceivedAt))
		assert.Equal(t, "50 08 25 cc 13 02 dc 46", data.RainRate.RawMessage)
		require.NotNil(t, data.Wind)
		assert.Equal(t, int16(8), data.Wind.Speed)
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for a rain reading without temperature")
	}
}

func TestWeatherProcessorHandleMessage(t *testing.T) {
	var wp WeatherProcessor
	for _, packet := range [][]byte{
		{0x20, 2, 0x9b, 0xba, 0x01, 0x8d, 0xe3, 0x21},
		{0x38, 5, 0x9f, 0xe1, 0, 0x88},
		{0x50, 0, 0xec, 0xff, 0x71, 0x0c, 0x8e, 0xcb},
		{0x70, 8, 0x9a, 0x05, 0xc1, 0x8e, 0x57, 0x56},
		{0x80, 1, 0xa2, 0x19, 0x89, 4, 0x45, 0x19},
		{0x90, 3, 0x8e, 0x0a, 0x61, 0x8a, 0x90, 0x0c},
		{0xa0, 6, 0x52, 0x83, 0x38, 0, 0x5a, 0xc8},
		{0xe0, 4, 0xc0, 0x40, 1, 2, 0xbf, 0x44},
	} {
		wp.handleMessage(createMessage(packet))
	}

	data := wp.data
	require.NotNil(t, data.Supercapacitor)
	assert.Equal(t, float32(2.48), data.Supercapacitor.Voltage)
	require.NotNil(t, data.BackupBattery)
	assert.Equal(t, float32(3), data.BackupBattery.Voltage)
	assert.True(t, data.BackupBattery.IsLow)
	require.NotNil(t, data.RainRate)
	assert.Zero(t, data.RainRate.SecondsBetweenTips)
	require.NotNil(t, data.Solar)
	assert.Equal(t, float32(23.0/300), data.Solar.Voltage)
	require.NotNil(t, data.Temperature)
	assert.Equal(t, float32(40.8), data.Temperature.Value)
	require.NotNil(t, data.WindGust)
	assert.Equal(t, int16(10), data.WindGust.Speed)
	assert.Equal(t, uint8(8), data.WindGust.IntervalsAgo)
	assert.Equal(t, uint8(10), data.WindGust.DirectionSector)
	require.NotNil(t, data.Humidity)
	assert.Equal(t, float32(89.9), data.Humidity.Value)
	require.NotNil(t, data.Rainfall)
	assert.Equal(t, int16(64), data.Rainfall.TotalClicks)
	require.NotNil(t, data.Wind)
	assert.Equal(t, int16(4), data.Wind.Speed)
	assert.Equal(t, data.Rainfall.RawMessage, data.Wind.RawMessage)
}

func TestWeatherProcessorRetryAndClear(t *testing.T) {
	server, uploads := newWeatherTestServer(t, http.StatusServiceUnavailable, http.StatusCreated)

	// Drive each send synchronously so the ticker cannot trigger a retry.
	wp := WeatherProcessor{serverURL: server.URL, apiKey: "test-key", httpClient: server.Client()}
	wp.handleMessage(createMessage([]byte{0xe0, 4, 0xc0, 0x40, 1, 2, 0xbf, 0x44}))
	wp.sendData()
	require.NotNil(t, wp.data.Rainfall)
	wp.sendData()
	assert.Empty(t, wp.data)
	wp.sendData() // No third request after a successful upload.
	require.Len(t, uploads, 2)
	first, retry := <-uploads, <-uploads
	require.NotNil(t, first.Rainfall)
	assert.Equal(t, first.Rainfall, retry.Rainfall)
}

func TestWeatherProcessorIgnoresUnknownMessage(t *testing.T) {
	var wp WeatherProcessor
	wp.handleMessage(createMessage([]byte{0xf0, 1, 2, 3, 4, 5}))
	assert.Empty(t, wp.data)
}

func TestWeatherProcessorStopSendsPendingWind(t *testing.T) {
	server, uploads := newWeatherTestServer(t, http.StatusCreated)
	wp := WeatherProcessor{
		serverURL:  server.URL,
		apiKey:     "test-key",
		httpClient: server.Client(),
		done:       make(chan struct{}),
	}

	// The temperature sensor is missing, but the packet still carries valid wind.
	wp.handleMessage(createMessage([]byte{0x80, 3, 0xdb, 0xff, 0xc8, 0, 0xab, 0xf8}))
	wp.Stop()

	require.Len(t, uploads, 1)
	data := <-uploads
	assert.Nil(t, data.Temperature)
	require.NotNil(t, data.Wind)
	assert.Equal(t, int16(3), data.Wind.Speed)
	assert.Empty(t, wp.data)
}
