package domain

import "time"

const (
	ProductSJCGoldBar  = "sjc_gold_bar"
	Product9999Ring    = "9999_gold_ring"
	SourcePNJEdge      = "pnj_edge"
	SourceSJCOfficial  = "sjc_official"
	SourceWebGiaSJC    = "webgia_sjc"
	DefaultThreshold   = int64(50000)
	ModeActive         = "active"
	ModeQuiet          = "quiet"
	VietnamLocation    = "Asia/Ho_Chi_Minh"
	RequiredSignalDays = 3
)

var ProductNames = map[string]string{
	ProductSJCGoldBar: "SJC Gold Bar",
	Product9999Ring:   "9999 Gold Ring",
}

var FixedProducts = []string{ProductSJCGoldBar, Product9999Ring}

type Quote struct {
	ID                int64
	ProductCode       string
	ProductName       string
	SourceCode        string
	ObservedAt        time.Time
	SourceUpdatedAt   time.Time
	BuyVNDPerTael     int64
	SellVNDPerTael    int64
	SourceProductCode string
	SourceProductName string
}

func (q Quote) DecisionPrice() int64 {
	return q.SellVNDPerTael
}

func (q Quote) Spread() int64 {
	return q.SellVNDPerTael - q.BuyVNDPerTael
}

type AlertBaseline struct {
	ProductCode    string
	QuoteID        int64
	DecisionPrice  int64
	ObservedAt     time.Time
	SourceCode     string
	SourceQuoteRef string
}

type MovementAlert struct {
	Quote    Quote
	Baseline AlertBaseline
	Delta    int64
}

type DailyClose struct {
	ProductCode   string
	Date          string
	DecisionPrice int64
	ObservedAt    time.Time
	QuoteID       int64
}

type SignalEvaluation struct {
	ProductCode string
	Ready       bool
	Fired       bool
	Reason      string
	Closes      []DailyClose
	Delta       int64
}

type Settings struct {
	WatcherMode       string
	AlertThreshold    int64
	CanonicalSource   string
	LastSummaryDateVN string
}
