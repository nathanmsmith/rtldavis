package processor

import (
	"bytes"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"log/slog"

	"github.com/nathanmsmith/rtldavis/protocol"
)

type WindDatum struct {
	Speed      int16     `json:"speed"`
	Direction  int16     `json:"direction"`
	ReceivedAt time.Time `json:"received_at"`
	RawMessage string    `json:"raw_message"`
}

type WindGustDatum struct {
	Speed           int16     `json:"speed"`
	IntervalsAgo    uint8     `json:"intervals_ago"`
	DirectionSector uint8     `json:"direction_sector"`
	ReceivedAt      time.Time `json:"received_at"`
	RawMessage      string    `json:"raw_message"`
}

type TemperatureDatum struct {
	Value      float32   `json:"value"`
	ReceivedAt time.Time `json:"received_at"`
	RawMessage string    `json:"raw_message"`
}

type HumidityDatum struct {
	Value      float32   `json:"value"`
	ReceivedAt time.Time `json:"received_at"`
	RawMessage string    `json:"raw_message"`
}

type RainRateDatum struct {
	SecondsBetweenTips float32   `json:"seconds_between_tips"`
	ReceivedAt         time.Time `json:"received_at"`
	RawMessage         string    `json:"raw_message"`
}

type RainfallDatum struct {
	TotalClicks int16     `json:"total_clicks"`
	ReceivedAt  time.Time `json:"received_at"`
	RawMessage  string    `json:"raw_message"`
}

type SupercapacitorDatum struct {
	Voltage          float32   `json:"voltage"`
	BackupBatteryLow bool      `json:"backup_battery_low"`
	ReceivedAt       time.Time `json:"received_at"`
	RawMessage       string    `json:"raw_message"`
}

type BackupBatteryDatum struct {
	Voltage    float32   `json:"voltage"` // Estimated from the raw count.
	RawCounts  uint16    `json:"raw_counts"`
	IsLow      bool      `json:"is_low"`
	ReceivedAt time.Time `json:"received_at"`
	RawMessage string    `json:"raw_message"`
}

type SolarDatum struct {
	Voltage    float32   `json:"voltage"`
	ReceivedAt time.Time `json:"received_at"`
	RawMessage string    `json:"raw_message"`
}

type WeatherDatum struct {
	Temperature *TemperatureDatum `json:"temperature"`
	Wind        *WindDatum        `json:"wind"`
	WindGust    *WindGustDatum    `json:"wind_gust"`
	RainRate    *RainRateDatum    `json:"rain_rate"`
	Rainfall    *RainfallDatum    `json:"rainfall"`
	Humidity    *HumidityDatum    `json:"humidity"`

	Supercapacitor *SupercapacitorDatum `json:"supercapacitor"`
	BackupBattery  *BackupBatteryDatum  `json:"backup_battery,omitempty"`
	Solar          *SolarDatum          `json:"solar"`

	SentAt time.Time `json:"sent_at"`
}

// POSTs weather data to a server every N seconds
// or when all data is collected.
type WeatherProcessor struct {
	data        WeatherDatum
	mutex       sync.Mutex
	batchSize   int
	interval    time.Duration
	serverURL   string
	apiKey      string
	messageChan chan protocol.Message
	done        chan struct{}
	httpClient  *http.Client
}

func NewWeatherProcessor(serverURL string, apiKey string, interval time.Duration, batchSize int) *WeatherProcessor {
	bp := &WeatherProcessor{
		batchSize:   batchSize,
		interval:    interval,
		serverURL:   serverURL,
		apiKey:      apiKey,
		messageChan: make(chan protocol.Message, batchSize),
		done:        make(chan struct{}),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:          100,
				MaxIdleConnsPerHost:   10,
				MaxConnsPerHost:       10,
				IdleConnTimeout:       90 * time.Second,
				TLSHandshakeTimeout:   10 * time.Second,
				ExpectContinueTimeout: 1 * time.Second,
				ForceAttemptHTTP2:     true,
			},
		},
	}

	// Start the background processing
	go bp.processMessages()
	go bp.sendDataPeriodically()

	return bp
}

func (wp *WeatherProcessor) hasSomeDataFields() bool {
	return wp.data.Temperature != nil
}

// func (wp *WeatherProcessor) hasAllDataFields() bool {
// 	return wp.data.Temperature != nil
// }

func (wp *WeatherProcessor) processMessages() {
	for {
		select {
		case message := <-wp.messageChan:
			wp.mutex.Lock()
			wp.handleMessage(message)
			wp.mutex.Unlock()
		case <-wp.done:
			return
		}
	}
}

func (wp *WeatherProcessor) handleMessage(message protocol.Message) {
	// Wind direction uses byte 4 even before the sensor-specific decoder runs.
	if len(message.Data) < 5 {
		slog.Error("Message too short for wind data", "raw_message", bytesToSpacedHex(message.Data))
		return
	}
	msgType := GetMessageType(message)
	slog.Info("Processing message", "raw_message", bytesToSpacedHex(message.Data), "message_type", msgType)

	windSpeed := DecodeWindSpeed(message)
	windDirection := DecodeWindDirection(message)

	switch msgType {

	case 0x02:
		voltage, err := DecodeSupercapacitor(message)
		if err == nil {
			wp.data.Supercapacitor = &SupercapacitorDatum{
				Voltage:          voltage,
				BackupBatteryLow: message.BatteryLow,
				ReceivedAt:       message.ReceivedAt,
				RawMessage:       bytesToSpacedHex(message.Data),
			}
			slog.Info("Saved supercapacitor reading", "voltage", voltage, "backup_battery_low", message.BatteryLow)
		} else {
			slog.Error("Could not decode supercapacitor voltage", "error", err)
		}

	case 0x03:
		counts, err := DecodeBackupBattery(message)
		if err == nil {
			// Applying the Vue power scale to the backup battery is provisional. See PACKET_ANALYSIS.md.
			voltage := float32(counts) / 300.0
			wp.data.BackupBattery = &BackupBatteryDatum{
				Voltage:    voltage,
				RawCounts:  counts,
				IsLow:      message.BatteryLow,
				ReceivedAt: message.ReceivedAt,
				RawMessage: bytesToSpacedHex(message.Data),
			}
			slog.Info("Saved probable backup battery reading", "voltage", voltage, "raw_counts", counts, "backup_battery_low", message.BatteryLow)
		} else {
			slog.Error("Could not decode backup battery reading", "error", err)
		}

	// UV Index
	// https://github.com/dekay/DavisRFM69/wiki/Message-Protocol#message-4-uv-index
	case 0x04:
		slog.Error("Detected a UV Index reading. This is unexpected!!")

	// Rain Rate
	case 0x05:
		secondsBetweenTips, err := DecodeRainRate(message)
		if err == nil {
			wp.data.RainRate = &RainRateDatum{
				SecondsBetweenTips: secondsBetweenTips,
				ReceivedAt:         message.ReceivedAt,
				RawMessage:         bytesToSpacedHex(message.Data),
			}
			slog.Info("Saved rain rate data, will send soon", "secondsBetweenTips", secondsBetweenTips)
		} else {
			slog.Error("Could not decode rain rate from packet", "error", err)
		}

	case 0x06:
		slog.Error("Detected a solar radiation reading. This is unexpected!!")

	// todo: Solar radiation?
	// https://github.com/dekay/DavisRFM69/wiki/Message-Protocol#message-6-solar-radiation
	// Dario says it's 0x07, Dekay 0x06
	// https://www.carluccio.de/davis-vue-hacking-part-2/
	case 0x07:
		voltage, err := DecodeSolarVoltage(message)
		if err == nil {
			wp.data.Solar = &SolarDatum{
				Voltage:    voltage,
				ReceivedAt: message.ReceivedAt,
				RawMessage: bytesToSpacedHex(message.Data),
			}
			slog.Info("Saved solar voltage data, will send soon", "voltage", voltage)
		} else {
			slog.Error("Could not decode temperature from packet", "error", err)
		}

	// Temperature
	case 0x08:
		temperature, err := DecodeTemperature(message)
		if err == nil {
			wp.data.Temperature = &TemperatureDatum{
				Value:      temperature,
				ReceivedAt: message.ReceivedAt,
				RawMessage: bytesToSpacedHex(message.Data),
			}
			slog.Info("Saved temperature data, will send soon", "temp", temperature)
		} else {
			slog.Error("Could not decode temperature from packet", "error", err)
		}

	// Wind gust (every 50 seconds)
	case 0x09:
		speed, intervalsAgo, directionSector, err := DecodeWindGust(message)
		if err == nil {
			wp.data.WindGust = &WindGustDatum{
				Speed:           speed,
				IntervalsAgo:    intervalsAgo,
				DirectionSector: directionSector,
				ReceivedAt:      message.ReceivedAt,
				RawMessage:      bytesToSpacedHex(message.Data),
			}
			slog.Info("Saved wind gust data, will send soon", "speed", speed, "intervals_ago", intervalsAgo, "direction_sector", directionSector)
		} else {
			slog.Error("Could not decode wind gust from packet", "error", err)
		}

	// Humidity (every 50 seconds)
	case 0x0A:
		humidity, err := DecodeHumidity(message)
		if err == nil {
			wp.data.Humidity = &HumidityDatum{
				Value:      humidity,
				ReceivedAt: message.ReceivedAt,
				RawMessage: bytesToSpacedHex(message.Data),
			}
			slog.Info("Saved humidity data, will send soon", "temp", humidity)
		} else {
			slog.Error("Could not decode humidity from packet", "error", err)
		}

	// Rain clicks
	case 0x0E:
		totalClicks, err := DecodeRainfall(message)
		if err == nil {
			wp.data.Rainfall = &RainfallDatum{
				TotalClicks: totalClicks,
				ReceivedAt:  message.ReceivedAt,
				RawMessage:  bytesToSpacedHex(message.Data),
			}
			slog.Info("Saved rainfall data, will send soon", "rainfallClicks", totalClicks)
		} else {
			slog.Error("Could not decode rainfall from packet", "error", err)
		}

	default:
		slog.Info("Unknown message type, skipping", "raw_message", bytesToSpacedHex(message.Data), "message_type", msgType)
		return
	}

	// Only reached for recognized message types
	wp.data.Wind = &WindDatum{
		Speed:      windSpeed,
		Direction:  windDirection,
		ReceivedAt: message.ReceivedAt,
		RawMessage: bytesToSpacedHex(message.Data),
	}
	slog.Info("Saved wind data, will send soon", "windspeed", windSpeed, "direction", windDirection)
}

func (bp *WeatherProcessor) sendDataPeriodically() {
	ticker := time.NewTicker(bp.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			bp.mutex.Lock()
			if bp.hasSomeDataFields() {
				bp.sendData()
			}
			bp.mutex.Unlock()
		case <-bp.done:
			return
		}
	}
}

func (wp *WeatherProcessor) sendData() {
	if !wp.hasSomeDataFields() {
		return
	}

	wp.data.SentAt = time.Now()
	payload, err := json.Marshal(wp.data)
	if err != nil {
		slog.Error("Error marshaling data to JSON", "error", err)
		return
	}

	// Create the HTTP POST request
	req, err := http.NewRequest("POST", wp.serverURL, bytes.NewBuffer(payload))
	if err != nil {
		slog.Error("Error creating POST request", "error", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", wp.apiKey)

	// Send the HTTP POST request
	resp, err := wp.httpClient.Do(req)
	if err != nil {
		slog.Error("Error POSTing data", "error", err, "payload", payload)
		return
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			slog.Error("Error closing response body", "error", closeErr)
		}
	}()

	slog.Info("Successfully POSTed weather data", "payload", payload)

	if resp.StatusCode != http.StatusCreated {
		slog.Error("Server returned non-Created status", "status", resp.Status)
		return
	}

	wp.clearData()
}

// Clear out any existing weather data.
func (wp *WeatherProcessor) clearData() {
	slog.Info("Clearing data")
	wp.data = WeatherDatum{}
}

func (wp *WeatherProcessor) AddMessage(message protocol.Message) {
	wp.messageChan <- message
}

func (bp *WeatherProcessor) Stop() {
	close(bp.done)

	// Send any remaining messages
	func() {
		bp.mutex.Lock()
		defer bp.mutex.Unlock()
		if bp.hasSomeDataFields() {
			bp.sendData()
		}
	}()

	// Close any idle connections
	if transport, ok := bp.httpClient.Transport.(*http.Transport); ok {
		transport.CloseIdleConnections()
	}
}

// func main() {
// 	// Example usage
// 	processor := NewBatchProcessor(
// 		"http://example.com/api/batch",
// 		5*time.Second, // Send every 5 seconds
// 		100,           // or when batch size reaches 100
// 	)
//
// 	// Example of adding messages
// 	go func() {
// 		for i := 0; i < 1000; i++ {
// 			processor.AddMessage("test message")
// 			time.Sleep(100 * time.Millisecond)
// 		}
// 	}()
//
// 	// Run for a minute then stop
// 	time.Sleep(1 * time.Minute)
// 	processor.Stop()
// }
