package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"assets-tracker/internal/domain"
	"assets-tracker/internal/source"
	"assets-tracker/internal/store"
	"assets-tracker/internal/telegram"
)

type App struct {
	store       *store.Store
	fetcher     source.Fetcher
	bot         *telegram.Client
	ownerChatID atomic.Int64
	loc         *time.Location
	logger      *log.Logger
	schedule    PollSchedule
}

func New(st *store.Store, fetcher source.Fetcher, bot *telegram.Client, ownerChatID int64, loc *time.Location, logger *log.Logger, schedule PollSchedule) *App {
	if logger == nil {
		logger = log.Default()
	}
	if len(schedule.Times) == 0 {
		schedule = DefaultPollSchedule()
	}
	a := &App{
		store:    st,
		fetcher:  fetcher,
		bot:      bot,
		loc:      loc,
		logger:   logger,
		schedule: schedule,
	}
	a.ownerChatID.Store(ownerChatID)
	return a
}

func (a *App) Startup(ctx context.Context) {
	result := a.RunPoll(ctx, PollOptions{AllowMarketMessages: false})
	message := "🚀 Assets Tracker đã khởi động.\n"
	if result.Err != nil {
		message += "📥 Lấy giá lúc khởi động: lỗi: " + result.Err.Error() + "\n"
	} else {
		message += fmt.Sprintf("📥 Lấy giá lúc khởi động: đã lưu %d báo giá.\n", result.StoredQuotes)
	}
	settings, err := a.store.Settings(ctx)
	if err == nil {
		message += fmt.Sprintf("⚙️ Chế độ: %s\n🎯 Ngưỡng cảnh báo: %s\n📡 Nguồn: %s", formatModeVI(settings.WatcherMode), domain.FormatVNDPerTaelVI(settings.AlertThreshold), formatSourceVI(settings.CanonicalSource))
	}
	if err := a.sendOwnerMessage(ctx, message); err != nil {
		a.logger.Printf("send startup status: %v", err)
	}
}

type PollOptions struct {
	AllowMarketMessages bool
}

type PollResult struct {
	StoredQuotes int
	Err          error
}

func (a *App) RunPoll(ctx context.Context, opts PollOptions) PollResult {
	settings, err := a.store.Settings(ctx)
	if err != nil {
		return PollResult{Err: err}
	}
	quotes, err := a.fetcher.Fetch(ctx)
	now := time.Now().UTC()
	if err != nil {
		failures, storeErr := a.store.RecordSourceFailure(ctx, a.fetcher.Code(), err.Error(), now)
		if storeErr != nil {
			return PollResult{Err: fmt.Errorf("fetch failed: %v; record source failure: %w", err, storeErr)}
		}
		if opts.AllowMarketMessages && settings.WatcherMode != domain.ModeQuiet && failures == 3 {
			text := fmt.Sprintf("⚠️ Cảnh báo nguồn dữ liệu\n📡 %s lỗi 3 lần liên tiếp.\n🧾 Lỗi mới nhất: %s", formatSourceVI(a.fetcher.Code()), err.Error())
			if sendErr := a.sendOwnerMessage(ctx, text); sendErr != nil {
				a.logger.Printf("send source health alert: %v", sendErr)
			}
		}
		return PollResult{Err: err}
	}
	if err := a.store.RecordSourceSuccess(ctx, a.fetcher.Code(), now); err != nil {
		return PollResult{Err: err}
	}

	alerts := []domain.MovementAlert{}
	for _, quote := range quotes {
		inserted, err := a.store.InsertQuote(ctx, quote)
		if err != nil {
			return PollResult{Err: err}
		}
		baseline, ok, err := a.store.AlertBaseline(ctx, inserted.ProductCode)
		if err != nil {
			return PollResult{Err: err}
		}
		if !ok {
			if err := a.store.SetAlertBaseline(ctx, inserted); err != nil {
				return PollResult{Err: err}
			}
			continue
		}
		if opts.AllowMarketMessages && settings.WatcherMode != domain.ModeQuiet {
			if triggered, delta := domain.MovementTriggered(inserted.DecisionPrice(), baseline.DecisionPrice, settings.AlertThreshold); triggered {
				alerts = append(alerts, domain.MovementAlert{Quote: inserted, Baseline: baseline, Delta: delta})
				if err := a.store.SetAlertBaseline(ctx, inserted); err != nil {
					return PollResult{Err: err}
				}
			}
		}
	}
	if len(alerts) > 0 {
		if err := a.sendOwnerMessage(ctx, a.formatAlertBatch(alerts)); err != nil {
			a.logger.Printf("send movement alert: %v", err)
		}
	}
	return PollResult{StoredQuotes: len(quotes)}
}

func (a *App) RunTelegramLoop(ctx context.Context) error {
	var offset int64
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		updates, err := a.bot.GetUpdates(ctx, offset, 30)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return err
			}
			a.logger.Printf("telegram getUpdates: %v", err)
			time.Sleep(3 * time.Second)
			continue
		}
		for _, update := range updates {
			offset = update.UpdateID + 1
			if update.Message == nil {
				continue
			}
			if update.Message.Chat.ID != a.ownerChatID.Load() {
				continue
			}
			if err := a.HandleCommand(ctx, update.Message.Text); err != nil {
				a.logger.Printf("handle command: %v", err)
			}
		}
	}
}

func (a *App) RunScheduler(ctx context.Context) error {
	for {
		next := nextPollTime(time.Now(), a.loc, a.schedule.Times)
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}

		result := a.RunPoll(ctx, PollOptions{AllowMarketMessages: true})
		if result.Err != nil {
			a.logger.Printf("poll run failed: %v", result.Err)
		}
		if isFinalPollTime(next, a.loc, a.schedule.Times) {
			if err := a.SendDailySummary(ctx, true); err != nil {
				a.logger.Printf("daily summary: %v", err)
			}
			if err := a.SendBuySignals(ctx, true); err != nil {
				a.logger.Printf("buy signals: %v", err)
			}
		}
	}
}

func (a *App) HandleCommand(ctx context.Context, text string) error {
	command, args := splitCommand(text)
	if command == "" {
		return nil
	}

	switch command {
	case "/status":
		return a.sendOwnerMessage(ctx, a.StatusText(ctx))
	case "/watch_on":
		if err := a.store.SetWatcherMode(ctx, domain.ModeActive); err != nil {
			return err
		}
		return a.sendOwnerMessage(ctx, "✅ Đã bật thông báo chủ động.\n📡 Bot vẫn polling mỗi giờ và sẽ gửi cảnh báo khi có biến động.")
	case "/watch_off":
		if err := a.store.SetWatcherMode(ctx, domain.ModeQuiet); err != nil {
			return err
		}
		return a.sendOwnerMessage(ctx, "🔕 Đã tắt thông báo chủ động.\n📦 Bot vẫn polling và lưu giá mỗi giờ.")
	case "/threshold":
		threshold, err := parseThreshold(args)
		if err != nil {
			return a.sendOwnerMessage(ctx, "💡 Cách dùng: /threshold 50000")
		}
		if err := a.store.SetAlertThreshold(ctx, threshold); err != nil {
			return err
		}
		return a.sendOwnerMessage(ctx, "🎯 Đã đặt ngưỡng cảnh báo: "+domain.FormatVNDPerTaelVI(threshold))
	case "/summary":
		return a.SendDailySummary(ctx, false)
	case "/signal":
		return a.sendOwnerMessage(ctx, a.SignalText(ctx))
	case "/help", "/start":
		return a.sendOwnerMessage(ctx, helpText())
	default:
		return a.sendOwnerMessage(ctx, helpText())
	}
}

func splitCommand(text string) (string, string) {
	text = strings.TrimSpace(text)
	if text == "" || !strings.HasPrefix(text, "/") {
		return "", ""
	}
	parts := strings.Fields(text)
	command := strings.ToLower(parts[0])
	if at := strings.IndexByte(command, '@'); at >= 0 {
		command = command[:at]
	}
	args := ""
	if len(parts) > 1 {
		args = strings.Join(parts[1:], " ")
	}
	return command, args
}

func parseThreshold(raw string) (int64, error) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	raw = strings.ReplaceAll(raw, ",", "")
	raw = strings.ReplaceAll(raw, "_", "")
	if strings.HasSuffix(raw, "k") {
		value, err := strconv.ParseInt(strings.TrimSuffix(raw, "k"), 10, 64)
		if err != nil {
			return 0, err
		}
		return value * 1000, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, err
	}
	if value <= 0 {
		return 0, fmt.Errorf("threshold must be positive")
	}
	return value, nil
}

func helpText() string {
	return strings.Join([]string{
		"🤖 Lệnh hỗ trợ:",
		"/status - xem trạng thái, nguồn dữ liệu, giá mới nhất",
		"/watch_on - bật thông báo chủ động",
		"/watch_off - tắt thông báo nhưng vẫn lưu giá",
		"/threshold 50000 - đặt ngưỡng cảnh báo theo VND/lượng",
		"/summary - gửi tổng kết hiện tại",
		"/signal - kiểm tra tín hiệu hồi giá",
	}, "\n")
}

func (a *App) StatusText(ctx context.Context) string {
	settings, err := a.store.Settings(ctx)
	if err != nil {
		return "⚠️ Lỗi trạng thái: " + err.Error()
	}
	failures, lastError, _ := a.store.SourceState(ctx, a.fetcher.Code())
	quotes, err := a.store.LatestQuotes(ctx)
	if err != nil {
		return "⚠️ Lỗi trạng thái: " + err.Error()
	}

	lines := []string{
		"📊 Trạng thái",
		"⚙️ Chế độ: " + formatModeVI(settings.WatcherMode),
		"📡 Nguồn: " + formatSourceVI(settings.CanonicalSource),
		"🎯 Ngưỡng cảnh báo: " + domain.FormatVNDPerTaelVI(settings.AlertThreshold),
		fmt.Sprintf("⚠️ Lỗi nguồn liên tiếp: %d", failures),
		"🗓️ Tổng kết tiếp theo: " + nextSummaryTime(time.Now(), a.loc, a.schedule.Times).Format("2006-01-02 15:04 MST"),
		"⏰ Lịch polling: " + formatPollTimesVN(a.schedule.Times),
		"💰 Giá mới nhất:",
	}
	if failures > 0 && lastError != "" {
		lines = append(lines, "🧾 Lỗi nguồn gần nhất: "+lastError)
	}
	if len(quotes) == 0 {
		lines = append(lines, "Chưa có báo giá nào.")
	} else {
		for _, quote := range quotes {
			lines = append(lines, "- "+domain.FormatQuoteLineVI(quote, a.loc))
		}
	}
	return strings.Join(lines, "\n")
}

func (a *App) SendDailySummary(ctx context.Context, proactive bool) error {
	settings, err := a.store.Settings(ctx)
	if err != nil {
		return err
	}
	if proactive && settings.WatcherMode == domain.ModeQuiet {
		return nil
	}
	today := time.Now().In(a.loc).Format("2006-01-02")
	if proactive && settings.LastSummaryDateVN == today {
		return nil
	}
	text, err := a.SummaryText(ctx)
	if err != nil {
		return err
	}
	if err := a.sendOwnerMessage(ctx, text); err != nil {
		return err
	}
	if proactive {
		return a.store.SetLastSummaryDate(ctx, today)
	}
	return nil
}

func (a *App) SummaryText(ctx context.Context) (string, error) {
	quotes, err := a.store.LatestQuotes(ctx)
	if err != nil {
		return "", err
	}
	lines := []string{"📌 Tổng kết trong ngày"}
	if len(quotes) == 0 {
		lines = append(lines, "Chưa có báo giá nào.")
		return strings.Join(lines, "\n"), nil
	}
	sort.Slice(quotes, func(i, j int) bool { return quotes[i].ProductCode < quotes[j].ProductCode })
	for _, quote := range quotes {
		lines = append(lines, "- "+domain.FormatQuoteLineVI(quote, a.loc))
	}
	return strings.Join(lines, "\n"), nil
}

func (a *App) SendBuySignals(ctx context.Context, proactive bool) error {
	settings, err := a.store.Settings(ctx)
	if err != nil {
		return err
	}
	if proactive && settings.WatcherMode == domain.ModeQuiet {
		return nil
	}
	today := time.Now().In(a.loc).Format("2006-01-02")
	signals := []domain.SignalEvaluation{}
	for _, product := range domain.FixedProducts {
		closes, err := a.store.RecentDailyCloses(ctx, product, a.loc, domain.RequiredSignalDays)
		if err != nil {
			return err
		}
		eval := domain.EvaluateRebound(product, closes, settings.AlertThreshold)
		if !eval.Fired {
			continue
		}
		if len(eval.Closes) == 0 || eval.Closes[len(eval.Closes)-1].Date != today {
			continue
		}
		exists, err := a.store.HasSignalRecord(ctx, product, today)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		signals = append(signals, eval)
	}
	if len(signals) == 0 {
		return nil
	}
	lines := []string{"🟢 Tín hiệu mua"}
	for _, signal := range signals {
		lines = append(lines, fmt.Sprintf("- %s: hồi +%s so với giá đóng ngày hôm qua", domain.ProductLabelVI(signal.ProductCode), domain.FormatVNDPerTaelVI(signal.Delta)))
	}
	if err := a.sendOwnerMessage(ctx, strings.Join(lines, "\n")); err != nil {
		return err
	}
	for _, signal := range signals {
		if err := a.store.InsertSignalRecord(ctx, signal.ProductCode, today, time.Now()); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) sendOwnerMessage(ctx context.Context, text string) error {
	chatID := a.ownerChatID.Load()
	err := a.bot.SendMessage(ctx, chatID, text)
	var migrated *telegram.ChatMigratedError
	if !errors.As(err, &migrated) || migrated.NewChatID == 0 {
		return err
	}

	a.ownerChatID.CompareAndSwap(chatID, migrated.NewChatID)
	a.logger.Printf("telegram owner chat migrated: update TELEGRAM_OWNER_CHAT_ID=%d in .env", migrated.NewChatID)

	notice := fmt.Sprintf(
		"⚠️ Nhóm Telegram đã chuyển thành supergroup.\nCập nhật .env:\nTELEGRAM_OWNER_CHAT_ID=%d\n\n%s",
		migrated.NewChatID,
		text,
	)
	return a.bot.SendMessage(ctx, migrated.NewChatID, notice)
}

func (a *App) SignalText(ctx context.Context) string {
	settings, err := a.store.Settings(ctx)
	if err != nil {
		return "⚠️ Lỗi tín hiệu: " + err.Error()
	}
	lines := []string{"📈 Tín hiệu"}
	for _, product := range domain.FixedProducts {
		closes, err := a.store.RecentDailyCloses(ctx, product, a.loc, domain.RequiredSignalDays)
		if err != nil {
			lines = append(lines, "- "+domain.ProductLabelVI(product)+": "+err.Error())
			continue
		}
		eval := domain.EvaluateRebound(product, closes, settings.AlertThreshold)
		if !eval.Ready {
			lines = append(lines, "- "+domain.ProductLabelVI(product)+": chưa đủ dữ liệu")
			continue
		}
		status := "chưa có tín hiệu"
		if eval.Fired {
			status = "🟢 CÓ TÍN HIỆU MUA"
		}
		lines = append(lines, fmt.Sprintf("- %s: %s (%s, biến động %s)", domain.ProductLabelVI(product), status, signalReasonVI(eval.Reason), domain.FormatVNDPerTaelVI(eval.Delta)))
	}
	return strings.Join(lines, "\n")
}

func (a *App) formatAlertBatch(alerts []domain.MovementAlert) string {
	lines := []string{"🚨 Cảnh báo biến động giá"}
	for _, alert := range alerts {
		direction := "📈 tăng"
		if alert.Quote.DecisionPrice() < alert.Baseline.DecisionPrice {
			direction = "📉 giảm"
		}
		lines = append(lines, fmt.Sprintf("- %s: bán %s (%s %s so với mốc) | mua %s | chênh %s",
			domain.ProductLabelVI(alert.Quote.ProductCode),
			domain.FormatVNDPerTaelVI(alert.Quote.SellVNDPerTael),
			direction,
			domain.FormatVNDPerTaelVI(alert.Delta),
			domain.FormatVNDPerTaelVI(alert.Quote.BuyVNDPerTael),
			domain.FormatVNDPerTaelVI(alert.Quote.Spread()),
		))
	}
	return strings.Join(lines, "\n")
}

func formatModeVI(mode string) string {
	switch mode {
	case domain.ModeActive:
		return "đang bật"
	case domain.ModeQuiet:
		return "im lặng"
	default:
		return mode
	}
}

func formatSourceVI(sourceCode string) string {
	switch sourceCode {
	case domain.SourcePNJEdge:
		return "PNJ Edge (pnj_edge)"
	case domain.SourceSJCOfficial:
		return "SJC chính thức (sjc_official)"
	case domain.SourceWebGiaSJC:
		return "WebGia SJC (webgia_sjc)"
	default:
		return sourceCode
	}
}

func signalReasonVI(reason string) string {
	switch reason {
	case "not enough history":
		return "chưa đủ dữ liệu"
	case "no prior daily decline":
		return "chưa có nhịp giảm trước đó"
	case "rebound is below threshold":
		return "mức hồi chưa đạt ngưỡng"
	case "rebound rule satisfied":
		return "đạt quy tắc hồi giá"
	default:
		return reason
	}
}
