package dsp

import (
	"bytes"
	crand "crypto/rand"
	"math"
	mrand "math/rand"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var cfg = NewPacketConfig(
	19200,
	14,
	16,
	80,
	"1100101110001001",
)

func TestByteToCmplxLUT(t *testing.T) {
	lut := NewByteToCmplxLUT()
	output := make([]complex128, 2)
	lut.Execute([]byte{0, 255, 128, 127}, output)

	assert.InDelta(t, -127.4/127.6, real(output[0]), 1e-12)
	assert.InDelta(t, 1, imag(output[0]), 1e-12)
	assert.InDelta(t, 0.6/127.6, real(output[1]), 1e-12)
	assert.InDelta(t, -0.4/127.6, imag(output[1]), 1e-12)

	assert.Panics(t, func() { lut.Execute([]byte{1, 2, 3}, output) })
	assert.Panics(t, func() { lut.Execute([]byte{1, 2, 3, 4, 5}, output) })
}

func TestRotateFs4(t *testing.T) {
	input := []complex128{1 + 2i, 3 + 4i, 5 + 6i, 7 + 8i, 9, 10, 11, 12}
	output := make([]complex128, len(input))

	RotateFs4(input, output)
	assert.Equal(t, []complex128{1 + 2i, -4 + 3i, -5 - 6i, 8 - 7i, 9, 10i, -11, -12i}, output)

	// Four rotations restore the input, including when rotating in place.
	RotateFs4(output, output)
	RotateFs4(output, output)
	RotateFs4(output, output)
	assert.Equal(t, input, output)
}

func TestFIR9ImpulseResponse(t *testing.T) {
	input := make([]complex128, 18)
	input[8] = 1 - 2i
	output := make([]complex128, 9)
	FIR9(input, output)

	want := []float64{
		0.017682261285, 0.048171339939, 0.122424706672, 0.197408519126,
		0.228626345955,
		0.197408519126, 0.122424706672, 0.048171339939, 0.017682261285,
	}
	for i, tap := range want {
		assert.InDelta(t, tap, real(output[i]), 1e-12, "I sample %d", i)
		assert.InDelta(t, -2*tap, imag(output[i]), 1e-12, "Q sample %d", i)
	}
}

func TestDiscriminate(t *testing.T) {
	input := []complex128{1, 1i, 1, 3 + 4i, -0.7 + 0.3i, 0.2 - 0.8i, 0}
	output := make([]float64, len(input)-1)
	Discriminate(input, output)

	// Complex division gives the same normalized change with different rounding.
	for i, got := range output {
		want := -imag(input[i+1] / input[i])
		assert.InDelta(t, want, got, 1e-12, "sample %d", i)
	}
}

func TestQuantize(t *testing.T) {
	input := []float64{-2, -math.SmallestNonzeroFloat64, math.Copysign(0, -1), 0, math.SmallestNonzeroFloat64, 2}
	output := make([]byte, len(input))
	Quantize(input, output)
	assert.Equal(t, []byte{1, 1, 1, 0, 0, 0}, output)
}

func TestNewPacketConfig(t *testing.T) {
	assert.Equal(t, 268800, cfg.SampleRate)
	assert.Equal(t, 224, cfg.PreambleLength)
	assert.Equal(t, 1120, cfg.PacketLength)
	assert.Equal(t, []byte{1, 1, 0, 0, 1, 0, 1, 1, 1, 0, 0, 0, 1, 0, 0, 1}, cfg.PreambleBytes)
	assert.Equal(t, 512, cfg.BlockSize)
	assert.Equal(t, 1024, cfg.BlockSize2)
	assert.Equal(t, 2048, cfg.BufferLength)
}

func TestPackAndSearch(t *testing.T) {
	cfg := NewPacketConfig(19200, 3, 3, 8, "101")
	d := NewDemodulator(&cfg)
	input := make([]byte, cfg.BufferLength)
	// Offset 0 contains two overlapping matches in 10101. Offset 2 has one.
	input[0], input[6], input[12] = 1, 1, 1
	input[5], input[11] = 1, 1
	d.Pack(input)
	assert.ElementsMatch(t, []int{0, 6, 5}, d.Search())

	clear(input)
	d.Pack(input)
	assert.Empty(t, d.Search())
}

func TestSlice(t *testing.T) {
	cfg := NewPacketConfig(19200, 2, 3, 8, "101")
	d := NewDemodulator(&cfg)
	// Two sampling offsets see the same packet.
	for i, bit := range []byte{1, 0, 1, 1, 0, 0, 0, 1} {
		d.Quantized[2*i], d.Quantized[2*i+1] = bit, bit
	}
	// A distinct packet starts in this block and ends in the next.
	last := cfg.BlockSize - 1
	for i, bit := range []byte{1, 0, 1, 0, 0, 1, 1, 0} {
		d.Quantized[last+2*i] = bit
	}

	got := d.Slice([]int{0, 1, last, cfg.BlockSize + 1})
	assert.Equal(t, []Packet{
		{Idx: 0, Data: []byte{0xb1}},
		{Idx: last, Data: []byte{0xa6}},
	}, got)
}

func TestDemodulateAcrossBlocks(t *testing.T) {
	// Rain packet from sample-log.txt with the preamble and over-the-air bit order.
	packet := []byte{0xcb, 0x89, 0x0a, 0x80, 0xd5, 0x7f, 0xce, 0x30, 0x52, 0x9e}
	const start = 400 // Split the preamble across the first two blocks.

	// Generate two FSK tones around -Fs/4, the shift undone by RotateFs4.
	samples := make([]byte, 2*cfg.BufferLength)
	phase := 0.0
	for i := range cfg.BufferLength {
		sin, cos := math.Sincos(phase)
		samples[2*i] = byte(128 + 100*cos)
		samples[2*i+1] = byte(128 + 100*sin)

		bit := (i - start) / cfg.SymbolLength
		step := -math.Pi / 8
		if i >= start && bit < len(packet)*8 && packet[bit/8]&(0x80>>(bit%8)) != 0 {
			step = math.Pi / 8
		}
		phase += step - math.Pi/2
	}

	// The packet should appear exactly once, when the receive buffer fills.
	d := NewDemodulator(&cfg)
	last := len(samples) - cfg.BlockSize2
	for block := range slices.Chunk(samples[:last], cfg.BlockSize2) {
		require.Empty(t, d.Demodulate(block))
	}
	previous := slices.Clone(d.Discriminated[cfg.BlockSize:])
	pkts := d.Demodulate(samples[last:])
	assert.Equal(t, samples, d.Raw)
	require.Len(t, d.Discriminated, len(d.Quantized))
	// Startup samples can be NaN, so compare their bit patterns.
	for i, sample := range previous {
		require.Equal(t, math.Float64bits(sample), math.Float64bits(d.Discriminated[i]), "sample %d", i)
	}
	require.Len(t, pkts, 1)
	assert.Equal(t, packet, pkts[0].Data)
	assert.GreaterOrEqual(t, pkts[0].Idx, start)
	assert.Less(t, pkts[0].Idx, start+cfg.SymbolLength)
	assert.Empty(t, d.Demodulate(make([]byte, cfg.BlockSize2)))
}

func TestReset(t *testing.T) {
	d := NewDemodulator(&cfg)
	block := bytes.Repeat([]byte{255, 127}, cfg.BlockSize)
	for range cfg.BufferLength / cfg.BlockSize {
		d.Demodulate(block)
	}
	d.Reset()

	fresh := NewDemodulator(&cfg)
	assert.Equal(t, fresh.Raw, d.Raw)
	assert.Equal(t, fresh.IQ, d.IQ)
	assert.Equal(t, fresh.Filtered, d.Filtered)
	assert.Equal(t, fresh.Discriminated, d.Discriminated)
	assert.Equal(t, fresh.Quantized, d.Quantized)
}

func BenchmarkByteToCmplxLUT(b *testing.B) {
	lut := NewByteToCmplxLUT()

	input := make([]byte, 512)
	output := make([]complex128, 256)

	_, err := crand.Read(input)
	if err != nil {
		b.Fatalf("Error with crand.Read: %v", err)
	}

	b.SetBytes(512)
	b.ReportAllocs()
	b.ResetTimer()

	for n := 0; n < b.N; n++ {
		lut.Execute(input, output)
	}
}

func BenchmarkFIR9(b *testing.B) {
	input := make([]complex128, 512+9)
	output := make([]complex128, 512)

	for idx := range input {
		input[idx] = complex(mrand.Float64(), mrand.Float64())
	}

	b.SetBytes(512)
	b.ReportAllocs()
	b.ResetTimer()

	for n := 0; n < b.N; n++ {
		FIR9(input, output)
	}
}

func BenchmarkDiscriminate(b *testing.B) {
	input := make([]complex128, 513)
	output := make([]float64, 512)

	for idx := range input {
		input[idx] = complex(mrand.Float64(), mrand.Float64())
	}

	b.SetBytes(512)
	b.ReportAllocs()
	b.ResetTimer()

	for n := 0; n < b.N; n++ {
		Discriminate(input, output)
	}
}

func BenchmarkQuantize(b *testing.B) {
	input := make([]float64, 512)
	output := make([]byte, 512)

	for idx := range input {
		input[idx] = mrand.Float64()
	}

	b.SetBytes(512)
	b.ReportAllocs()
	b.ResetTimer()

	for n := 0; n < b.N; n++ {
		Quantize(input, output)
	}
}

func BenchmarkPack(b *testing.B) {
	d := NewDemodulator(&cfg)

	b.SetBytes(512)
	b.ReportAllocs()
	b.ResetTimer()

	for n := 0; n < b.N; n++ {
		d.Pack(d.Quantized)
	}
}

func BenchmarkSearch(b *testing.B) {
	d := NewDemodulator(&cfg)

	b.SetBytes(512)
	b.ReportAllocs()
	b.ResetTimer()

	for n := 0; n < b.N; n++ {
		d.Search()
	}
}

func BenchmarkDemodulator(b *testing.B) {
	d := NewDemodulator(&cfg)

	block := make([]byte, d.Cfg.BlockSize2)

	b.SetBytes(int64(d.Cfg.BlockSize))
	b.ReportAllocs()
	b.ResetTimer()

	for n := 0; n < b.N; n++ {
		d.Demodulate(block)
	}
}
