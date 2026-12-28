package main

import (
	"flag"
	"testing"
)

func TestUploaderRequiresServerURL(t *testing.T) {
	for _, tt := range []struct {
		name         string
		args         []string
		wantUploader bool
	}{
		{"omitted", nil, false},
		{"empty", []string{"-gs="}, false},
		{"configured", []string{"-gs", "https://example.invalid/weather"}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fs := flag.NewFlagSet("rtldavis", flag.ContinueOnError)
			url, key := uploadFlags(fs)
			if err := fs.Parse(tt.args); err != nil {
				t.Fatal(err)
			}
			uploader := newUploader(*url, *key)
			if uploader != nil {
				t.Cleanup(uploader.Stop)
			}
			if (uploader != nil) != tt.wantUploader {
				t.Fatalf("uploader started = %t, want %t", uploader != nil, tt.wantUploader)
			}
		})
	}
}
