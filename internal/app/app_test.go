package app

import "testing"

func TestParseThreshold(t *testing.T) {
	cases := map[string]int64{
		"50000":  50000,
		"50k":    50000,
		"50,000": 50000,
	}
	for input, want := range cases {
		got, err := parseThreshold(input)
		if err != nil {
			t.Fatalf("parseThreshold(%q): %v", input, err)
		}
		if got != want {
			t.Fatalf("parseThreshold(%q) = %d, want %d", input, got, want)
		}
	}
}

func TestSplitCommand(t *testing.T) {
	command, args := splitCommand("/threshold@MyBot 50k")
	if command != "/threshold" || args != "50k" {
		t.Fatalf("command=%q args=%q", command, args)
	}
}
