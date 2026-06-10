package source

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"assets-tracker/internal/domain"
)

const DefaultSJCGoldURL = "https://sjc.com.vn/xml/tygiavang.xml"

type SJCFetcher struct {
	URL        string
	HTTPClient *http.Client
	Location   *time.Location
}

func NewSJCFetcher(url string, client *http.Client, loc *time.Location) *SJCFetcher {
	if url == "" {
		url = DefaultSJCGoldURL
	}
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	return &SJCFetcher{URL: url, HTTPClient: client, Location: loc}
}

func (f *SJCFetcher) Code() string {
	return domain.SourceSJCOfficial
}

func (f *SJCFetcher) Fetch(ctx context.Context) ([]domain.Quote, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/xml,text/xml,*/*")
	req.Header.Set("User-Agent", "assets-tracker/0.1")

	resp, err := f.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("sjc source status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	return ParseSJCQuotes(body, time.Now(), f.Location)
}

type sjcRoot struct {
	RateList sjcRateList `xml:"ratelist"`
}

type sjcRateList struct {
	Updated string    `xml:"updated,attr"`
	Unit    string    `xml:"unit,attr"`
	Cities  []sjcCity `xml:"city"`
}

type sjcCity struct {
	Name  string    `xml:"name,attr"`
	Items []sjcItem `xml:"item"`
}

type sjcItem struct {
	Type string `xml:"type,attr"`
	Buy  string `xml:"buy,attr"`
	Sell string `xml:"sell,attr"`
}

func ParseSJCQuotes(body []byte, observedAt time.Time, loc *time.Location) ([]domain.Quote, error) {
	var root sjcRoot
	if err := xml.Unmarshal(body, &root); err != nil {
		return nil, err
	}
	if len(root.RateList.Cities) == 0 {
		return nil, errors.New("sjc source returned no cities")
	}

	cities := orderSJCCities(root.RateList.Cities)
	sourceUpdatedAt := parseSJCUpdateDate(root.RateList.Updated, loc)
	quotesByProduct := map[string]domain.Quote{}
	for _, city := range cities {
		for _, item := range city.Items {
			productCode, ok := mapSJCProduct(item.Type)
			if !ok {
				continue
			}
			if _, exists := quotesByProduct[productCode]; exists {
				continue
			}
			buy, err := parseSJCPriceToVNDPerTael(item.Buy)
			if err != nil {
				return nil, fmt.Errorf("parse sjc buy price for %q: %w", item.Type, err)
			}
			sell, err := parseSJCPriceToVNDPerTael(item.Sell)
			if err != nil {
				return nil, fmt.Errorf("parse sjc sell price for %q: %w", item.Type, err)
			}
			quotesByProduct[productCode] = domain.Quote{
				ProductCode:       productCode,
				ProductName:       domain.ProductLabel(productCode),
				SourceCode:        domain.SourceSJCOfficial,
				ObservedAt:        observedAt.UTC(),
				SourceUpdatedAt:   sourceUpdatedAt,
				BuyVNDPerTael:     buy,
				SellVNDPerTael:    sell,
				SourceProductCode: sourceProductCode(productCode),
				SourceProductName: strings.TrimSpace(item.Type),
			}
		}
	}

	quotes := make([]domain.Quote, 0, len(domain.FixedProducts))
	for _, product := range domain.FixedProducts {
		quote, ok := quotesByProduct[product]
		if !ok {
			return nil, fmt.Errorf("sjc source missing tracked product %s", product)
		}
		quotes = append(quotes, quote)
	}
	return quotes, nil
}

func orderSJCCities(cities []sjcCity) []sjcCity {
	ordered := make([]sjcCity, 0, len(cities))
	for _, city := range cities {
		if isHCMCity(city.Name) {
			ordered = append(ordered, city)
		}
	}
	for _, city := range cities {
		if !isHCMCity(city.Name) {
			ordered = append(ordered, city)
		}
	}
	return ordered
}

func isHCMCity(name string) bool {
	normalized := normalizeVietnamese(name)
	return strings.Contains(normalized, "ho chi minh") || strings.Contains(normalized, "hcm")
}

func mapSJCProduct(itemType string) (string, bool) {
	normalized := normalizeVietnamese(itemType)
	if strings.Contains(normalized, "nhan") && strings.Contains(normalized, "sjc") && (strings.Contains(normalized, "99,99") || strings.Contains(normalized, "99.99") || strings.Contains(normalized, "9999")) {
		return domain.Product9999Ring, true
	}
	if strings.Contains(normalized, "vang sjc") && (strings.Contains(normalized, "1l") || strings.Contains(normalized, "1kg") || strings.Contains(normalized, "10l")) {
		return domain.ProductSJCGoldBar, true
	}
	return "", false
}

func sourceProductCode(productCode string) string {
	switch productCode {
	case domain.ProductSJCGoldBar:
		return "SJC_BAR"
	case domain.Product9999Ring:
		return "SJC_RING_9999"
	default:
		return productCode
	}
}

func parseSJCPriceToVNDPerTael(value string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, errors.New("empty price")
	}
	var digits strings.Builder
	for _, r := range value {
		if unicode.IsDigit(r) {
			digits.WriteRune(r)
		}
	}
	if digits.Len() == 0 {
		return 0, fmt.Errorf("no digits in %q", value)
	}
	price, err := strconv.ParseInt(digits.String(), 10, 64)
	if err != nil {
		return 0, err
	}
	if price < 1_000_000 {
		price *= 1000
	}
	return price, nil
}

func parseSJCUpdateDate(value string, loc *time.Location) time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}
	}
	if loc == nil {
		loc = time.Local
	}
	layouts := []string{
		"02/01/2006 15:04:05",
		"02/01/2006 15:04",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
	}
	for _, layout := range layouts {
		t, err := time.ParseInLocation(layout, value, loc)
		if err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

func normalizeVietnamese(value string) string {
	replacer := strings.NewReplacer(
		"á", "a", "à", "a", "ả", "a", "ã", "a", "ạ", "a", "ă", "a", "ắ", "a", "ằ", "a", "ẳ", "a", "ẵ", "a", "ặ", "a", "â", "a", "ấ", "a", "ầ", "a", "ẩ", "a", "ẫ", "a", "ậ", "a",
		"Á", "a", "À", "a", "Ả", "a", "Ã", "a", "Ạ", "a", "Ă", "a", "Ắ", "a", "Ằ", "a", "Ẳ", "a", "Ẵ", "a", "Ặ", "a", "Â", "a", "Ấ", "a", "Ầ", "a", "Ẩ", "a", "Ẫ", "a", "Ậ", "a",
		"é", "e", "è", "e", "ẻ", "e", "ẽ", "e", "ẹ", "e", "ê", "e", "ế", "e", "ề", "e", "ể", "e", "ễ", "e", "ệ", "e",
		"É", "e", "È", "e", "Ẻ", "e", "Ẽ", "e", "Ẹ", "e", "Ê", "e", "Ế", "e", "Ề", "e", "Ể", "e", "Ễ", "e", "Ệ", "e",
		"í", "i", "ì", "i", "ỉ", "i", "ĩ", "i", "ị", "i", "Í", "i", "Ì", "i", "Ỉ", "i", "Ĩ", "i", "Ị", "i",
		"ó", "o", "ò", "o", "ỏ", "o", "õ", "o", "ọ", "o", "ô", "o", "ố", "o", "ồ", "o", "ổ", "o", "ỗ", "o", "ộ", "o", "ơ", "o", "ớ", "o", "ờ", "o", "ở", "o", "ỡ", "o", "ợ", "o",
		"Ó", "o", "Ò", "o", "Ỏ", "o", "Õ", "o", "Ọ", "o", "Ô", "o", "Ố", "o", "Ồ", "o", "Ổ", "o", "Ỗ", "o", "Ộ", "o", "Ơ", "o", "Ớ", "o", "Ờ", "o", "Ở", "o", "Ỡ", "o", "Ợ", "o",
		"ú", "u", "ù", "u", "ủ", "u", "ũ", "u", "ụ", "u", "ư", "u", "ứ", "u", "ừ", "u", "ử", "u", "ữ", "u", "ự", "u",
		"Ú", "u", "Ù", "u", "Ủ", "u", "Ũ", "u", "Ụ", "u", "Ư", "u", "Ứ", "u", "Ừ", "u", "Ử", "u", "Ữ", "u", "Ự", "u",
		"ý", "y", "ỳ", "y", "ỷ", "y", "ỹ", "y", "ỵ", "y", "Ý", "y", "Ỳ", "y", "Ỷ", "y", "Ỹ", "y", "Ỵ", "y",
		"đ", "d", "Đ", "d",
	)
	return strings.ToLower(replacer.Replace(strings.TrimSpace(value)))
}
