package domain

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func FormatVND(v int64) string {
	return formatVNDNumber(v) + " VND/tael"
}

func FormatVNDPerTaelVI(v int64) string {
	return formatVNDNumber(v) + " VND/lượng"
}

func formatVNDNumber(v int64) string {
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	s := strconv.FormatInt(v, 10)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return sign + b.String()
}

func FormatTimeVN(t time.Time, loc *time.Location) string {
	if t.IsZero() {
		return "unknown"
	}
	return t.In(loc).Format("2006-01-02 15:04")
}

func ProductLabel(productCode string) string {
	if name, ok := ProductNames[productCode]; ok {
		return name
	}
	return productCode
}

func ProductLabelVI(productCode string) string {
	switch productCode {
	case ProductSJCGoldBar:
		return "Vàng miếng SJC"
	case Product9999Ring:
		return "Nhẫn vàng 9999"
	default:
		return ProductLabel(productCode)
	}
}

func FormatQuoteLine(q Quote, loc *time.Location) string {
	return fmt.Sprintf("%s: buy %s | sell %s | spread %s | %s",
		ProductLabel(q.ProductCode),
		FormatVND(q.BuyVNDPerTael),
		FormatVND(q.SellVNDPerTael),
		FormatVND(q.Spread()),
		FormatTimeVN(q.ObservedAt, loc),
	)
}

func FormatQuoteLineVI(q Quote, loc *time.Location) string {
	return fmt.Sprintf("💰 %s: mua %s | bán %s | chênh %s | 🕒 %s",
		ProductLabelVI(q.ProductCode),
		FormatVNDPerTaelVI(q.BuyVNDPerTael),
		FormatVNDPerTaelVI(q.SellVNDPerTael),
		FormatVNDPerTaelVI(q.Spread()),
		FormatTimeVN(q.ObservedAt, loc),
	)
}
