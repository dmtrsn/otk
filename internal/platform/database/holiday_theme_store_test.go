package database

import "testing"

func TestDecodeHolidayThemePalettePreservesInvalidValuesForServiceValidation(t *testing.T) {
	palette, err := decodeHolidayThemePalette([]byte(`{"primary":"#0B3B60","accent":123}`))
	if err != nil {
		t.Fatalf("decodeHolidayThemePalette() error = %v", err)
	}
	if palette["primary"] != "#0B3B60" || palette["accent"] != "123" {
		t.Fatalf("decoded palette = %#v", palette)
	}

	if _, err := decodeHolidayThemePalette([]byte(`[]`)); err == nil {
		t.Fatal("decodeHolidayThemePalette() accepted a non-object palette")
	}
}
