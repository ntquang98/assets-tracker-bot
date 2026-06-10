package source

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"assets-tracker/internal/domain"
)

const DefaultWebGiaSJCURL = "https://webgia.com/gia-vang/sjc/"

var (
	webGiaRowRE       = regexp.MustCompile(`(?is)<tr[^>]*>(.*?)</tr>`)
	webGiaTHRE        = regexp.MustCompile(`(?is)<th[^>]*>(.*?)</th>`)
	webGiaTDRE        = regexp.MustCompile(`(?is)<td[^>]*>(.*?)</td>`)
	webGiaTagRE       = regexp.MustCompile(`(?is)<[^>]+>`)
	webGiaTimestampRE = regexp.MustCompile(`([0-9]{1,2}:[0-9]{2}:[0-9]{2}\s+[0-9]{2}/[0-9]{2}/[0-9]{4})`)
)

type WebGiaSJCFetcher struct {
	URL        string
	HTTPClient *http.Client
	Location   *time.Location
}

func NewWebGiaSJCFetcher(url string, client *http.Client, loc *time.Location) *WebGiaSJCFetcher {
	if url == "" {
		url = DefaultWebGiaSJCURL
	}
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	return &WebGiaSJCFetcher{URL: url, HTTPClient: client, Location: loc}
}

func (f *WebGiaSJCFetcher) Code() string {
	return domain.SourceWebGiaSJC
}

func (f *WebGiaSJCFetcher) Fetch(ctx context.Context) ([]domain.Quote, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "text/html,*/*")
	req.Header.Set("User-Agent", "assets-tracker/0.1")

	resp, err := f.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("webgia sjc source status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	return ParseWebGiaSJCQuotes(body, time.Now(), f.Location)
}

func ParseWebGiaSJCQuotes(body []byte, observedAt time.Time, loc *time.Location) ([]domain.Quote, error) {
	htmlText := string(body)
	sourceUpdatedAt := parseWebGiaUpdateDate(htmlText, loc)
	rows := webGiaRowRE.FindAllStringSubmatch(htmlText, -1)
	if len(rows) == 0 {
		return nil, errors.New("webgia sjc source returned no table rows")
	}

	currentCity := ""
	quotesByProduct := map[string]domain.Quote{}
	for _, row := range rows {
		rowHTML := row[1]
		if th := webGiaTHRE.FindStringSubmatch(rowHTML); len(th) == 2 {
			currentCity = cleanWebGiaText(th[1])
		}
		if !isHCMCity(currentCity) {
			continue
		}

		tdMatches := webGiaTDRE.FindAllStringSubmatch(rowHTML, -1)
		if len(tdMatches) < 3 {
			continue
		}
		productName := cleanWebGiaText(tdMatches[0][1])
		productCode, ok := mapSJCProduct(productName)
		if !ok {
			continue
		}
		if _, exists := quotesByProduct[productCode]; exists {
			continue
		}

		buy, err := parseWebGiaVNDPerChiToVNDPerTael(cleanWebGiaText(tdMatches[1][1]))
		if err != nil {
			return nil, fmt.Errorf("parse webgia buy price for %q: %w", productName, err)
		}
		sell, err := parseWebGiaVNDPerChiToVNDPerTael(cleanWebGiaText(tdMatches[2][1]))
		if err != nil {
			return nil, fmt.Errorf("parse webgia sell price for %q: %w", productName, err)
		}
		quotesByProduct[productCode] = domain.Quote{
			ProductCode:       productCode,
			ProductName:       domain.ProductLabel(productCode),
			SourceCode:        domain.SourceWebGiaSJC,
			ObservedAt:        observedAt.UTC(),
			SourceUpdatedAt:   sourceUpdatedAt,
			BuyVNDPerTael:     buy,
			SellVNDPerTael:    sell,
			SourceProductCode: sourceProductCode(productCode),
			SourceProductName: productName,
		}
	}

	quotes := make([]domain.Quote, 0, len(domain.FixedProducts))
	for _, product := range domain.FixedProducts {
		quote, ok := quotesByProduct[product]
		if !ok {
			return nil, fmt.Errorf("webgia sjc source missing tracked product %s", product)
		}
		quotes = append(quotes, quote)
	}
	return quotes, nil
}

func cleanWebGiaText(value string) string {
	value = webGiaTagRE.ReplaceAllString(value, "")
	value = html.UnescapeString(value)
	return strings.Join(strings.Fields(value), " ")
}

func parseWebGiaVNDPerChiToVNDPerTael(value string) (int64, error) {
	var digits strings.Builder
	for _, r := range value {
		if unicode.IsDigit(r) {
			digits.WriteRune(r)
		}
	}
	if digits.Len() == 0 {
		return 0, fmt.Errorf("no digits in %q", value)
	}
	perChi, err := strconv.ParseInt(digits.String(), 10, 64)
	if err != nil {
		return 0, err
	}
	if perChi <= 0 {
		return 0, errors.New("price must be positive")
	}
	return perChi * 10, nil
}

func parseWebGiaUpdateDate(value string, loc *time.Location) time.Time {
	matches := webGiaTimestampRE.FindStringSubmatch(value)
	if len(matches) != 2 {
		return time.Time{}
	}
	if loc == nil {
		loc = time.Local
	}
	t, err := time.ParseInLocation("15:04:05 02/01/2006", matches[1], loc)
	if err != nil {
		return time.Time{}
	}
	return t.UTC()
}
