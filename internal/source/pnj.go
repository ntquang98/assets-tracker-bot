package source

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"assets-tracker/internal/domain"
)

const DefaultPNJGoldURL = "https://edge-api.pnj.io/ecom-frontend/v1/get-gold-price?zone=00"

type PNJFetcher struct {
	URL        string
	HTTPClient *http.Client
	Location   *time.Location
}

func NewPNJFetcher(url string, client *http.Client, loc *time.Location) *PNJFetcher {
	if url == "" {
		url = DefaultPNJGoldURL
	}
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	return &PNJFetcher{URL: url, HTTPClient: client, Location: loc}
}

func (f *PNJFetcher) Code() string {
	return domain.SourcePNJEdge
}

func (f *PNJFetcher) Fetch(ctx context.Context) ([]domain.Quote, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "assets-tracker/0.1")

	resp, err := f.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("pnj source status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	return ParsePNJQuotes(body, time.Now(), f.Location)
}

type pnjResponse struct {
	Data       []pnjPriceRow `json:"data"`
	UpdateDate string        `json:"updateDate"`
}

type pnjPriceRow struct {
	Code string    `json:"masp"`
	Name string    `json:"tensp"`
	Buy  pnjNumber `json:"giamua"`
	Sell pnjNumber `json:"giaban"`
}

type pnjNumber struct {
	Valid bool
	Value int64
}

func (n *pnjNumber) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "" || raw == `""` || raw == "null" {
		n.Valid = false
		return nil
	}
	raw = strings.Trim(raw, `"`)
	raw = strings.ReplaceAll(raw, ",", "")
	raw = strings.TrimSpace(raw)
	if raw == "" {
		n.Valid = false
		return nil
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return err
	}
	n.Valid = true
	n.Value = int64(v)
	return nil
}

func ParsePNJQuotes(body []byte, observedAt time.Time, loc *time.Location) ([]domain.Quote, error) {
	var resp pnjResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, errors.New("pnj source returned no rows")
	}

	sourceUpdatedAt := parsePNJUpdateDate(resp.UpdateDate, loc)
	quotes := make([]domain.Quote, 0, 2)
	for _, row := range resp.Data {
		productCode, ok := mapPNJProduct(row.Code)
		if !ok {
			continue
		}
		if !row.Buy.Valid || !row.Sell.Valid {
			return nil, fmt.Errorf("pnj row %s is missing buy or sell price", row.Code)
		}
		quotes = append(quotes, domain.Quote{
			ProductCode:       productCode,
			ProductName:       domain.ProductLabel(productCode),
			SourceCode:        domain.SourcePNJEdge,
			ObservedAt:        observedAt.UTC(),
			SourceUpdatedAt:   sourceUpdatedAt,
			BuyVNDPerTael:     pnjThousandsVNDPerChiToVNDPerTael(row.Buy.Value),
			SellVNDPerTael:    pnjThousandsVNDPerChiToVNDPerTael(row.Sell.Value),
			SourceProductCode: row.Code,
			SourceProductName: row.Name,
		})
	}
	if len(quotes) != 2 {
		return nil, fmt.Errorf("pnj source returned %d tracked products, want 2", len(quotes))
	}
	return quotes, nil
}

func mapPNJProduct(code string) (string, bool) {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "SJC":
		return domain.ProductSJCGoldBar, true
	case "N24K":
		return domain.Product9999Ring, true
	default:
		return "", false
	}
}

func pnjThousandsVNDPerChiToVNDPerTael(v int64) int64 {
	return v * 10000
}

func parsePNJUpdateDate(value string, loc *time.Location) time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}
	}
	if loc == nil {
		loc = time.Local
	}
	t, err := time.ParseInLocation("02/01/2006 15:04:05", value, loc)
	if err != nil {
		return time.Time{}
	}
	return t.UTC()
}
