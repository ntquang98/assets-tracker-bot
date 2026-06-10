package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"assets-tracker/internal/domain"
)

func TestLoadConfigReadsDotEnv(t *testing.T) {
	unsetEnvForTest(t, "TELEGRAM_BOT_TOKEN", "TELEGRAM_OWNER_CHAT_ID", "DB_PATH", "CANONICAL_SOURCE", "PNJ_GOLD_URL", "SJC_GOLD_URL", "WEBGIA_SJC_URL", "POLL_TIMES_VN", "PORT")

	dir := t.TempDir()
	originalWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(originalWD)
	})

	dotEnv := "TELEGRAM_BOT_TOKEN=test-token\nTELEGRAM_OWNER_CHAT_ID=12345\nDB_PATH=data/test.db\nCANONICAL_SOURCE=sjc_official\nSJC_GOLD_URL=https://example.test/sjc.xml\nWEBGIA_SJC_URL=https://example.test/webgia-sjc\nPOLL_TIMES_VN=09:05,12:35,16:05\nPORT=8080\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(dotEnv), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TelegramBotToken != "test-token" {
		t.Fatalf("token = %q", cfg.TelegramBotToken)
	}
	if cfg.TelegramOwnerChatID != 12345 {
		t.Fatalf("owner chat id = %d", cfg.TelegramOwnerChatID)
	}
	if cfg.DBPath != "data/test.db" {
		t.Fatalf("db path = %q", cfg.DBPath)
	}
	if cfg.CanonicalSource != domain.SourceSJCOfficial {
		t.Fatalf("canonical source = %q", cfg.CanonicalSource)
	}
	if cfg.SJCGoldURL != "https://example.test/sjc.xml" {
		t.Fatalf("sjc url = %q", cfg.SJCGoldURL)
	}
	if cfg.WebGiaSJCURL != "https://example.test/webgia-sjc" {
		t.Fatalf("webgia sjc url = %q", cfg.WebGiaSJCURL)
	}
	if len(cfg.PollTimesVN) != 3 {
		t.Fatalf("poll times len = %d", len(cfg.PollTimesVN))
	}
	if cfg.Port != "8080" {
		t.Fatalf("port = %q", cfg.Port)
	}
}

func TestNewFetcherSelectsSJC(t *testing.T) {
	loc, err := time.LoadLocation(domain.VietnamLocation)
	if err != nil {
		t.Fatal(err)
	}
	fetcher, err := newFetcher(config{CanonicalSource: domain.SourceSJCOfficial}, loc)
	if err != nil {
		t.Fatal(err)
	}
	if fetcher.Code() != domain.SourceSJCOfficial {
		t.Fatalf("fetcher code = %q", fetcher.Code())
	}
}

func TestNewFetcherSelectsWebGiaSJC(t *testing.T) {
	loc, err := time.LoadLocation(domain.VietnamLocation)
	if err != nil {
		t.Fatal(err)
	}
	fetcher, err := newFetcher(config{CanonicalSource: domain.SourceWebGiaSJC}, loc)
	if err != nil {
		t.Fatal(err)
	}
	if fetcher.Code() != domain.SourceWebGiaSJC {
		t.Fatalf("fetcher code = %q", fetcher.Code())
	}
}

func TestLoadDotEnvDoesNotOverrideExistingEnv(t *testing.T) {
	t.Setenv("TELEGRAM_BOT_TOKEN", "real-env-token")

	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	if err := os.WriteFile(path, []byte("TELEGRAM_BOT_TOKEN=file-token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := loadDotEnv(path); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("TELEGRAM_BOT_TOKEN"); got != "real-env-token" {
		t.Fatalf("TELEGRAM_BOT_TOKEN = %q", got)
	}
}

func unsetEnvForTest(t *testing.T, keys ...string) {
	t.Helper()
	original := map[string]*string{}
	for _, key := range keys {
		if value, ok := os.LookupEnv(key); ok {
			copy := value
			original[key] = &copy
		} else {
			original[key] = nil
		}
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		for key, value := range original {
			if value == nil {
				_ = os.Unsetenv(key)
				continue
			}
			_ = os.Setenv(key, *value)
		}
	})
}
