package source

import (
	"context"
	"os"
	"testing"
	"time"

	"assets-tracker/internal/domain"
)

func TestParsePNJQuotes(t *testing.T) {
	loc, err := time.LoadLocation(domain.VietnamLocation)
	if err != nil {
		t.Fatal(err)
	}
	body := []byte(`{
		"data":[
			{"masp":"SJC","tensp":"Vang mieng SJC 999.9","giaban":13940,"giamua":13440},
			{"masp":"N24K","tensp":"Nhan Tron PNJ 999.9","giaban":13940,"giamua":13440},
			{"masp":"24K","tensp":"Other","giaban":13800,"giamua":13300}
		],
		"updateDate":"10/06/2026 10:09:28"
	}`)

	quotes, err := ParsePNJQuotes(body, time.Date(2026, 6, 10, 6, 30, 0, 0, time.UTC), loc)
	if err != nil {
		t.Fatal(err)
	}
	if len(quotes) != 2 {
		t.Fatalf("len(quotes) = %d, want 2", len(quotes))
	}
	if quotes[0].ProductCode != domain.ProductSJCGoldBar {
		t.Fatalf("first product = %s", quotes[0].ProductCode)
	}
	if quotes[0].SellVNDPerTael != 139400000 {
		t.Fatalf("sell = %d, want 139400000", quotes[0].SellVNDPerTael)
	}
	if quotes[0].BuyVNDPerTael != 134400000 {
		t.Fatalf("buy = %d, want 134400000", quotes[0].BuyVNDPerTael)
	}
	if quotes[0].SourceUpdatedAt.IsZero() {
		t.Fatal("source updated time was not parsed")
	}
}

func TestPNJFetcherLive(t *testing.T) {
	if os.Getenv("LIVE_SOURCE") != "1" {
		t.Skip("set LIVE_SOURCE=1 to test the live PNJ endpoint")
	}
	loc, err := time.LoadLocation(domain.VietnamLocation)
	if err != nil {
		t.Fatal(err)
	}
	fetcher := NewPNJFetcher("", nil, loc)
	quotes, err := fetcher.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(quotes) != 2 {
		t.Fatalf("len(quotes) = %d, want 2", len(quotes))
	}
	for _, quote := range quotes {
		if quote.SellVNDPerTael <= 0 || quote.BuyVNDPerTael <= 0 {
			t.Fatalf("invalid quote: %+v", quote)
		}
	}
}
