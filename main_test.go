package main

import "testing"

func TestValidTransmitterMask(t *testing.T) {
	for _, mask := range []int{-1, 0, 256, 257} {
		if validTransmitterMask(mask) {
			t.Errorf("accepted invalid transmitter mask %d", mask)
		}
	}
	for _, mask := range []int{1, 5, 128, 255} {
		if !validTransmitterMask(mask) {
			t.Errorf("rejected valid transmitter mask %d", mask)
		}
	}
}
