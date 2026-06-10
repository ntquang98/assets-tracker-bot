package source

import (
	"context"
	"os"
	"testing"
	"time"

	"assets-tracker/internal/domain"
)

func TestParseWebGiaSJCQuotes(t *testing.T) {
	loc, err := time.LoadLocation(domain.VietnamLocation)
	if err != nil {
		t.Fatal(err)
	}
	body := []byte(`
	<h1>WebGia SJC <small>- Updated at 16:30:03 10/06/2026</small></h1>
	<table>
	<tr><th rowspan="12">HCM</th><td>Vang SJC 1L, 10L, 1KG</td><td class="text-right">13.330.000</td><td class="text-right">13.830.000</td></tr>
	<tr><td>Vang nhan SJC 99,99% 1 chi, 2 chi, 5 chi</td><td class="text-right">13.320.000</td><td class="text-right">13.820.000</td></tr>
	</table>`)

	quotes, err := ParseWebGiaSJCQuotes(body, time.Date(2026, 6, 10, 9, 35, 0, 0, time.UTC), loc)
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

func TestWebGiaSJCFetcherLive(t *testing.T) {
	if os.Getenv("LIVE_WEBGIA_SJC_SOURCE") != "1" {
		t.Skip("set LIVE_WEBGIA_SJC_SOURCE=1 to test the live WebGia SJC endpoint")
	}
	loc, err := time.LoadLocation(domain.VietnamLocation)
	if err != nil {
		t.Fatal(err)
	}
	fetcher := NewWebGiaSJCFetcher("", nil, loc)
	quotes, err := fetcher.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(quotes) != 2 {
		t.Fatalf("len(quotes) = %d, want 2", len(quotes))
	}
}
