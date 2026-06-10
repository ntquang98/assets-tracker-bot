package source

import (
	"context"
	"os"
	"testing"
	"time"

	"assets-tracker/internal/domain"
)

func TestParseSJCQuotes(t *testing.T) {
	loc, err := time.LoadLocation(domain.VietnamLocation)
	if err != nil {
		t.Fatal(err)
	}
	body := []byte(`<?xml version="1.0" encoding="utf-8"?>
<root>
  <ratelist updated="10/06/2026 16:10:04" unit="ngàn đồng/lượng">
    <city name="Hồ Chí Minh">
      <item type="Vàng SJC 1L, 10L, 1KG" buy="133.300" sell="138.300" />
      <item type="Vàng nhẫn SJC 99,99% 1 chỉ, 2 chỉ, 5 chỉ" buy="133.200" sell="138.200" />
    </city>
  </ratelist>
</root>`)

	quotes, err := ParseSJCQuotes(body, time.Date(2026, 6, 10, 9, 30, 0, 0, time.UTC), loc)
	if err != nil {
		t.Fatal(err)
	}
	if len(quotes) != 2 {
		t.Fatalf("len(quotes) = %d, want 2", len(quotes))
	}
	if quotes[0].ProductCode != domain.ProductSJCGoldBar {
		t.Fatalf("first product = %s", quotes[0].ProductCode)
	}
	if quotes[0].BuyVNDPerTael != 133300000 || quotes[0].SellVNDPerTael != 138300000 {
		t.Fatalf("bar quote = %+v", quotes[0])
	}
	if quotes[1].ProductCode != domain.Product9999Ring {
		t.Fatalf("second product = %s", quotes[1].ProductCode)
	}
	if quotes[1].BuyVNDPerTael != 133200000 || quotes[1].SellVNDPerTael != 138200000 {
		t.Fatalf("ring quote = %+v", quotes[1])
	}
	if quotes[0].SourceUpdatedAt.IsZero() {
		t.Fatal("source updated time was not parsed")
	}
}

func TestParseSJCPriceToVNDPerTael(t *testing.T) {
	cases := map[string]int64{
		"33.070":    33070000,
		"139.400":   139400000,
		"139400":    139400000,
		"139400000": 139400000,
	}
	for input, want := range cases {
		got, err := parseSJCPriceToVNDPerTael(input)
		if err != nil {
			t.Fatalf("parseSJCPriceToVNDPerTael(%q): %v", input, err)
		}
		if got != want {
			t.Fatalf("parseSJCPriceToVNDPerTael(%q) = %d, want %d", input, got, want)
		}
	}
}

func TestSJCFetcherLive(t *testing.T) {
	if os.Getenv("LIVE_SJC_SOURCE") != "1" {
		t.Skip("set LIVE_SJC_SOURCE=1 to test the live SJC endpoint")
	}
	loc, err := time.LoadLocation(domain.VietnamLocation)
	if err != nil {
		t.Fatal(err)
	}
	fetcher := NewSJCFetcher("", nil, loc)
	quotes, err := fetcher.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(quotes) != 2 {
		t.Fatalf("len(quotes) = %d, want 2", len(quotes))
	}
}
