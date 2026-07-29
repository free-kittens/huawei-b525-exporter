package main

import "testing"

func TestParseUnitNumber(t *testing.T) {
	cases := []struct {
		input string
		want  float64
	}{
		{"-91dBm", -91},
		{"10MHz", 10},
		{"3dB", 3},
	}

	for _, c := range cases {
		got := parseUnitNumber(c.input)
		if got == nil {
			t.Fatalf("expected value for %q", c.input)
		}
		if *got != c.want {
			t.Fatalf("parseUnitNumber(%q)=%v want %v", c.input, *got, c.want)
		}
	}
}

func TestParseKeyedValues(t *testing.T) {
	got := parseKeyedValues("DL:6400 UL:24400")
	if got["DL"] == nil || got["UL"] == nil {
		t.Fatalf("expected DL and UL to be parsed")
	}
	if *got["DL"] != 6400 {
		t.Fatalf("DL=%v want 6400", *got["DL"])
	}
	if *got["UL"] != 24400 {
		t.Fatalf("UL=%v want 24400", *got["UL"])
	}
}

func TestSanitizeLabel(t *testing.T) {
	got := sanitizeLabel("TM[4]")
	want := "tm_4_"
	if got != want {
		t.Fatalf("sanitizeLabel=%q want %q", got, want)
	}
}
