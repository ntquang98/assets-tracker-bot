package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"assets-tracker/internal/domain"
)

func TestStoreDefaultsAndDailyCloses(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	settings, err := s.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if settings.AlertThreshold != domain.DefaultThreshold {
		t.Fatalf("threshold = %d", settings.AlertThreshold)
	}
	if settings.WatcherMode != domain.ModeActive {
		t.Fatalf("mode = %s", settings.WatcherMode)
	}

	loc, err := time.LoadLocation(domain.VietnamLocation)
	if err != nil {
		t.Fatal(err)
	}
	for i, price := range []int64{139500000, 139300000, 139360000} {
		observed := time.Date(2026, 6, 8+i, 20, 0, 0, 0, loc)
		_, err := s.InsertQuote(ctx, domain.Quote{
			ProductCode:       domain.ProductSJCGoldBar,
			ProductName:       domain.ProductLabel(domain.ProductSJCGoldBar),
			SourceCode:        domain.SourcePNJEdge,
			ObservedAt:        observed,
			BuyVNDPerTael:     price - 5000000,
			SellVNDPerTael:    price,
			SourceProductCode: "SJC",
			SourceProductName: "SJC",
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	closes, err := s.RecentDailyCloses(ctx, domain.ProductSJCGoldBar, loc, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(closes) != 3 {
		t.Fatalf("len(closes) = %d", len(closes))
	}
	if closes[2].Date != "2026-06-10" || closes[2].DecisionPrice != 139360000 {
		t.Fatalf("latest close = %+v", closes[2])
	}
}
