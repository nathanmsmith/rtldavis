package dsp

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestByteFinderSkipTables(t *testing.T) {
	finder := makeByteFinder([]byte("mississi"))
	assert.Equal(t, 8, finder.badCharSkip['x']) // absent
	assert.Equal(t, 1, finder.badCharSkip['s']) // rightmost occurrence
	assert.Equal(t, 3, finder.badCharSkip['i']) // ignore the final byte

	// The two good-suffix cases documented on byteFinder.
	// "issi" occurs earlier in the pattern, three positions to the left.
	assert.Equal(t, 3+4, finder.goodSuffixSkip[3])
	// Only the "abc" at the end of "xxabc" matches a prefix.
	finder = makeByteFinder([]byte("abcxxxabc"))
	assert.Equal(t, 6+5, finder.goodSuffixSkip[3])
}

func TestLongestCommonSuffix(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"", "abc", 0},
		{"abc", "abd", 0},
		{"abc", "abc", 3},
		{"mississi", "issi", 4},
		{"abcxxxabc", "yyxxabc", 5},
		{"\x01\x00\xff", "\x00\x00\xff", 2},
	}
	for _, tt := range tests {
		a, b := []byte(tt.a), []byte(tt.b)
		assert.Equal(t, tt.want, longestCommonSuffix(a, b), "%q and %q", a, b)
		assert.Equal(t, tt.want, longestCommonSuffix(b, a), "%q and %q", b, a)
	}
}

func FuzzByteFinder(f *testing.F) {
	f.Add([]byte{}, []byte{})
	f.Add([]byte{}, []byte("abc"))
	f.Add([]byte("abc"), []byte{})
	f.Add([]byte("abc"), []byte("ab"))
	f.Add([]byte("a"), []byte("aba"))
	f.Add([]byte("abc"), []byte("abc"))
	f.Add([]byte("abc"), []byte("abxabx"))
	f.Add([]byte("mississi"), []byte("xxxmississi"))
	f.Add([]byte("abcxxxabc"), []byte("abcXxxabcxxxabc"))
	f.Add([]byte{0, 1, 0}, []byte{1, 0, 1, 0, 1, 0})
	f.Add([]byte{0xff, 0}, []byte{0, 0x80, 0xff, 0})

	f.Fuzz(func(t *testing.T, pattern, text []byte) {
		// Building the suffix table can take quadratic time for repeated bytes.
		if len(pattern) > 256 {
			t.Skip()
		}
		want := bytes.Index(text, pattern)
		got := makeByteFinder(pattern).next(text)
		if got != want {
			t.Fatalf("search for %q in %q returned %d, want %d", pattern, text, got, want)
		}
	})
}
