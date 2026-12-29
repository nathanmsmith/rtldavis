package protocol

import (
	"math"
	"math/bits"
	"testing"
	"time"

	"github.com/nathanmsmith/rtldavis/dsp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPacketConfig(t *testing.T) {
	cfg := NewPacketConfig(14)

	assert.Equal(t, 19200, cfg.BitRate)
	assert.Equal(t, 14, cfg.SymbolLength)
	assert.Equal(t, 268800, cfg.SampleRate)
	assert.Equal(t, "1100101110001001", cfg.Preamble)
	assert.Equal(t, 16, cfg.PreambleSymbols)
	assert.Equal(t, 80, cfg.PacketSymbols)
}

func TestChannelHopping(t *testing.T) {
	tests := []struct {
		region        string
		channelCount  int
		firstFreq     int
		secondChannel int
		secondFreq    int
	}{
		{"US", 51, 902419338, 19, 911952597},
		{"NZ", 51, 921070709, 19, 923678802},
		{"EU", 5, 868077250, 2, 868317250},
	}

	for _, tt := range tests {
		t.Run(tt.region, func(t *testing.T) {
			p := NewParser(14, tt.region)
			require.Equal(t, tt.channelCount, p.ChannelCount)
			assert.Equal(t, Hop{ChannelFreq: tt.firstFreq}, p.SetHop(0, 0))
			second := Hop{ChannelIdx: tt.secondChannel, ChannelFreq: tt.secondFreq, Transmitter: 7}
			assert.Equal(t, second, p.SetHop(1, 7))
			assert.Equal(t, second, p.SetHop(p.ChannelCount+1, 7))

			for seq := range p.ChannelCount {
				channel := p.SeqToHop(seq)
				assert.Equal(t, channel, p.SetHop(seq, 0).ChannelIdx)
				assert.Equal(t, seq, p.HopToSeq(channel))
				assert.Equal(t, channel, p.SeqToHop(seq+p.ChannelCount))
				assert.Equal(t, seq, p.HopToSeq(channel+p.ChannelCount))
			}
		})
	}
}

func TestHopString(t *testing.T) {
	hop := Hop{ChannelIdx: 19, ChannelFreq: 911952597, FreqCorr: -42, Transmitter: 3}
	assert.Equal(t, "{ChannelIdx:19 ChannelFreq:911952597 FreqError:-42 Transmitter:3}", hop.String())
}

// wirePacket adds the preamble and puts each byte in over-the-air bit order.
func wirePacket(idx int, data []byte) dsp.Packet {
	pkt := dsp.Packet{Idx: idx, Data: []byte{0xcb, 0x89}}
	for _, b := range data {
		pkt.Data = append(pkt.Data, bits.Reverse8(b))
	}
	return pkt
}

func TestParseFiltersInvalidAndDuplicatePackets(t *testing.T) {
	p := NewParser(14, "US")
	// Messages from sample-log.txt, including their original CRCs.
	rain := []byte{0x50, 0x01, 0xab, 0xfe, 0x73, 0x0c, 0x4a, 0x79}
	temp := []byte{0x80, 0x01, 0xb3, 0x1d, 0xf9, 0x07, 0xcc, 0xf0}
	corrupt := wirePacket(20, temp)
	corrupt.Data[3] ^= 1

	msgs := p.Parse([]dsp.Packet{
		wirePacket(10, rain),
		corrupt,
		wirePacket(30, rain),
		wirePacket(40, temp),
	})

	require.Len(t, msgs, 2)
	assert.Equal(t, dsp.Packet{Idx: 10, Data: rain}, msgs[0].Packet)
	assert.Equal(t, dsp.Packet{Idx: 40, Data: temp}, msgs[1].Packet)
	assert.Equal(t, byte(0), msgs[0].ID)
	assert.False(t, msgs[0].BatteryLow)
}

func TestFrequencyCorrection(t *testing.T) {
	p := NewParser(14, "EU")
	p.SetHop(1, 0)
	data := []byte{0x81, 0x00, 0x00, 0x59, 0x45, 0x00, 0xa3, 0xe6}
	idx := p.Cfg.SymbolLength + 3 // Start off the symbol grid.

	// Bias the balanced preamble by 110.5 Hz so the measured error
	// truncates to -110 Hz, away from a floating-point rounding boundary.
	bias := 110.5 * 2 * math.Pi / float64(p.Cfg.SampleRate)
	for i, bit := range p.Cfg.PreambleBytes {
		p.Discriminated[idx+i*p.Cfg.SymbolLength] = bias + float64(bit) - 0.5
	}
	require.Len(t, p.Parse([]dsp.Packet{wirePacket(idx, data)}), 1)

	// The packet came from transmitter 1 on hop 1.
	assert.Equal(t, 0, p.SetHop(1, 0).FreqCorr)
	assert.Equal(t, 0, p.SetHop(2, 1).FreqCorr)
	assert.Equal(t, -10, p.SetHop(1, 1).FreqCorr)

	// Each zero-error reading reduces the original reading's weight
	// until it drops out of the ten-reading history.
	clear(p.Discriminated)
	for i := 1; i <= 10; i++ {
		require.Len(t, p.Parse([]dsp.Packet{wirePacket(idx, data)}), 1)
		assert.Equal(t, -10+i, p.SetHop(1, 1).FreqCorr, "after %d zero-error readings", i)
	}
}

func TestFrequencyErrorIgnoresSamplesAfterPacket(t *testing.T) {
	for _, start := range []int{120, 138, 397} {
		var want int
		for _, tail := range []float64{0, -.35, .35} {
			p := NewParser(14, "US")
			data := wirePacket(0, []byte{0x80, 0x01, 0xb3, 0x1d, 0xf9, 0x07, 0xcc, 0xf0}).Data
			// Generate FSK around -Fs/4, varying only the tone after the packet.
			samples := make([]byte, p.Cfg.BufferLength*2)
			phase := 0.0
			for i := range p.Cfg.BufferLength {
				s, c := math.Sincos(phase)
				samples[i*2] = byte(128 + 100*c)
				samples[i*2+1] = byte(128 + 100*s)
				bit := (i - start) / p.Cfg.SymbolLength
				step := -math.Pi / 8
				if bit >= len(data)*8 {
					step = tail
				} else if i >= start && data[bit/8]&(0x80>>(bit%8)) != 0 {
					step = math.Pi / 8
				}
				phase += step - math.Pi/2
			}
			var msgs []Message
			for len(samples) > 0 {
				msgs = append(msgs, p.Parse(p.Demodulate(samples[:p.Cfg.BlockSize2]))...)
				samples = samples[p.Cfg.BlockSize2:]
			}
			require.Len(t, msgs, 1)
			got := p.freqerrTrChList[msgs[0].ID][p.hopPattern[p.hopIdx]][0]
			if tail == 0 {
				want = got
			} else {
				assert.Equal(t, want, got, "packet start %d, tail %f", start, tail)
			}
		}
	}
}

func TestNewMessage(t *testing.T) {
	data := []byte{0x8d, 0x01, 0xb3, 0x1d, 0xf9, 0x07, 0x82, 0xb3}
	pkt := dsp.Packet{Idx: 42, Data: append([]byte{0xd3, 0x91}, data...)}

	start := time.Now()
	msg := NewMessage(pkt)
	assert.WithinRange(t, msg.ReceivedAt, start, time.Now())
	assert.Equal(t, 42, msg.Idx)
	assert.Equal(t, byte(5), msg.ID)
	assert.True(t, msg.BatteryLow)
	assert.Equal(t, "{ID:5}", msg.String())

	// Reusing the packet buffer must not change the message.
	clear(pkt.Data)
	assert.Equal(t, data, msg.Data)
}

func TestSwapBitOrder(t *testing.T) {
	for i := range 256 {
		b := byte(i)
		assert.Equal(t, bits.Reverse8(b), SwapBitOrder(b), "input %08b", b)
	}
}
