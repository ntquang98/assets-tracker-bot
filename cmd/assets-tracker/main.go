package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"assets-tracker/internal/app"
	"assets-tracker/internal/domain"
	"assets-tracker/internal/source"
	"assets-tracker/internal/store"
	"assets-tracker/internal/telegram"
)

type config struct {
	TelegramBotToken    string
	TelegramOwnerChatID int64
	DBPath              string
	CanonicalSource     string
	PNJGoldURL          string
	SJCGoldURL          string
	WebGiaSJCURL        string
	PollTimesVN         []time.Duration
	Port                string
}

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)
	cfg, err := loadConfig()
	if err != nil {
		logger.Fatal(err)
	}

	loc, err := time.LoadLocation(domain.VietnamLocation)
	if err != nil {
		logger.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, cfg.DBPath)
	if err != nil {
		logger.Fatal(err)
	}
	defer st.Close()

	fetcher, err := newFetcher(cfg, loc)
	if err != nil {
		logger.Fatal(err)
	}
	if err := st.SetCanonicalSource(ctx, fetcher.Code()); err != nil {
		logger.Fatal(err)
	}
	bot := telegram.NewClient(cfg.TelegramBotToken, nil)
	application := app.New(st, fetcher, bot, cfg.TelegramOwnerChatID, loc, logger, app.PollSchedule{Times: cfg.PollTimesVN})

	if cfg.Port != "" {
		go serveHealth(ctx, cfg.Port, logger)
	}

	application.Startup(ctx)

	go func() {
		if err := application.RunScheduler(ctx); err != nil && err != context.Canceled {
			logger.Printf("scheduler stopped: %v", err)
			stop()
		}
	}()

	if err := application.RunTelegramLoop(ctx); err != nil && err != context.Canceled {
		logger.Fatal(err)
	}
}

func loadConfig() (config, error) {
	if err := loadDotEnv(".env"); err != nil {
		return config{}, err
	}
	ownerChatID, err := strconv.ParseInt(os.Getenv("TELEGRAM_OWNER_CHAT_ID"), 10, 64)
	if err != nil || ownerChatID == 0 {
		return config{}, fmt.Errorf("TELEGRAM_OWNER_CHAT_ID must be set to your Telegram chat ID")
	}
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		return config{}, fmt.Errorf("TELEGRAM_BOT_TOKEN must be set")
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "data/assets-tracker.db"
	}
	pnjURL := os.Getenv("PNJ_GOLD_URL")
	if pnjURL == "" {
		pnjURL = source.DefaultPNJGoldURL
	}
	sjcURL := os.Getenv("SJC_GOLD_URL")
	if sjcURL == "" {
		sjcURL = source.DefaultSJCGoldURL
	}
	webGiaSJCURL := os.Getenv("WEBGIA_SJC_URL")
	if webGiaSJCURL == "" {
		webGiaSJCURL = source.DefaultWebGiaSJCURL
	}
	canonicalSource := os.Getenv("CANONICAL_SOURCE")
	if canonicalSource == "" {
		canonicalSource = domain.SourcePNJEdge
	}
	pollTimes, err := app.ParsePollTimesVN(os.Getenv("POLL_TIMES_VN"))
	if err != nil {
		return config{}, err
	}
	return config{
		TelegramBotToken:    token,
		TelegramOwnerChatID: ownerChatID,
		DBPath:              dbPath,
		CanonicalSource:     canonicalSource,
		PNJGoldURL:          pnjURL,
		SJCGoldURL:          sjcURL,
		WebGiaSJCURL:        webGiaSJCURL,
		PollTimesVN:         pollTimes,
		Port:                os.Getenv("PORT"),
	}, nil
}

func newFetcher(cfg config, loc *time.Location) (source.Fetcher, error) {
	switch cfg.CanonicalSource {
	case domain.SourcePNJEdge:
		return source.NewPNJFetcher(cfg.PNJGoldURL, nil, loc), nil
	case domain.SourceSJCOfficial:
		return source.NewSJCFetcher(cfg.SJCGoldURL, nil, loc), nil
	case domain.SourceWebGiaSJC:
		return source.NewWebGiaSJCFetcher(cfg.WebGiaSJCURL, nil, loc), nil
	default:
		return nil, fmt.Errorf("unsupported CANONICAL_SOURCE %q; use %s, %s, or %s", cfg.CanonicalSource, domain.SourcePNJEdge, domain.SourceSJCOfficial, domain.SourceWebGiaSJC)
	}
}

func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("%s:%d: expected KEY=VALUE", path, lineNumber)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" {
			return fmt.Errorf("%s:%d: empty key", path, lineNumber)
		}
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func serveHealth(ctx context.Context, port string, logger *log.Logger) {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()
	logger.Printf("health endpoint listening on :%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Printf("health endpoint stopped: %v", err)
	}
}
