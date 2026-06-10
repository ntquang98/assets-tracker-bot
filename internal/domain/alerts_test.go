package domain

import "testing"

func TestMovementTriggeredUsesAbsoluteCumulativeDelta(t *testing.T) {
	triggered, delta := MovementTriggered(139450000, 139390000, 50000)
	if !triggered {
		t.Fatal("expected movement to trigger")
	}
	if delta != 60000 {
		t.Fatalf("delta = %d, want 60000", delta)
	}
}

func TestMovementTriggeredIgnoresSmallMove(t *testing.T) {
	triggered, delta := MovementTriggered(139430000, 139390000, 50000)
	if triggered {
		t.Fatal("expected small movement to be ignored")
	}
	if delta != 40000 {
		t.Fatalf("delta = %d, want 40000", delta)
	}
}

func TestEvaluateRebound(t *testing.T) {
	closes := []DailyClose{
		{ProductCode: ProductSJCGoldBar, Date: "2026-06-08", DecisionPrice: 139500000},
		{ProductCode: ProductSJCGoldBar, Date: "2026-06-09", DecisionPrice: 139300000},
		{ProductCode: ProductSJCGoldBar, Date: "2026-06-10", DecisionPrice: 139360000},
	}

	eval := EvaluateRebound(ProductSJCGoldBar, closes, 50000)
	if !eval.Ready || !eval.Fired {
		t.Fatalf("eval = %+v, want fired rebound", eval)
	}
	if eval.Delta != 60000 {
		t.Fatalf("delta = %d, want 60000", eval.Delta)
	}
}

func TestEvaluateReboundRequiresThreeCloses(t *testing.T) {
	eval := EvaluateRebound(ProductSJCGoldBar, []DailyClose{
		{Date: "2026-06-09", DecisionPrice: 139300000},
		{Date: "2026-06-10", DecisionPrice: 139360000},
	}, 50000)
	if eval.Ready || eval.Fired {
		t.Fatalf("eval = %+v, want not ready", eval)
	}
}
