# Assets Tracker

Personal Telegram bot for watching Vietnam gold prices. MVP tracks:

- SJC Gold Bar
- 9999 Gold Ring
- PNJ edge API as the first canonical source
- optional official SJC XML source
- optional WebGia SJC page source
- configurable wall-clock polling times in `Asia/Ho_Chi_Minh`
- text-only Telegram commands and proactive messages
- SQLite persistence

## Commands

- `/status`
- `/watch_on`
- `/watch_off`
- `/threshold 50000`
- `/summary`
- `/signal`

`/watch_off` enables Quiet Mode: polling and storage continue, but proactive market messages are muted.

## Run Locally

Create a Telegram bot with BotFather, get your chat ID, then create `.env` from `.env.example`:

```powershell
Copy-Item .env.example .env
notepad .env
rtk go run ./cmd/assets-tracker
```

The app loads `.env` automatically for local development. Real environment variables still win over `.env` when both are set, which is useful on deployment hosts.

If Telegram reports that a group was upgraded to a supergroup, use the new negative chat ID printed in the bot log:

```text
telegram owner chat migrated: update TELEGRAM_OWNER_CHAT_ID=-100...
```

Update `.env` with that new `TELEGRAM_OWNER_CHAT_ID` and restart the bot.

## Deploy Notes

For Railway, use SQLite only on a persistent volume.

Step-by-step Railway deployment: [docs/deploy-railway.md](docs/deploy-railway.md).

For Oracle Cloud Always Free, see [docs/deploy-oracle-always-free.md](docs/deploy-oracle-always-free.md).

Recommended env:

```text
TELEGRAM_BOT_TOKEN=...
TELEGRAM_OWNER_CHAT_ID=...
DB_PATH=/data/assets-tracker.db
POLL_TIMES_VN=09:05,12:35,16:05
PORT=8080
```

Mount the Railway volume at `/data`.

## Schedule

The bot uses `Asia/Ho_Chi_Minh` for all polling and daily boundaries.

Default polling times are chosen for Vietnam gold update windows:

```text
POLL_TIMES_VN=09:05,12:35,16:05
```

Use comma-separated `HH:MM` values. The app sorts the values and sends the proactive daily summary after the final poll time of the day. Startup fetch stays collection-only, so restarting the process does not send market alerts or buy signals immediately.

## Sources

The default source is:

```text
https://edge-api.pnj.io/ecom-frontend/v1/get-gold-price?zone=00
```

PNJ publishes values as `1,000 VND/chi`; the app stores integer `VND/tael` by multiplying source values by `10,000`.

For SJC-priced page data, use WebGia:

```text
CANONICAL_SOURCE=webgia_sjc
WEBGIA_SJC_URL=https://webgia.com/gia-vang/sjc/
```

WebGia publishes values as `VND/chi`; the app stores integer `VND/tael` by multiplying source values by `10`.

You can also try the official SJC XML source:

```text
CANONICAL_SOURCE=sjc_official
SJC_GOLD_URL=https://sjc.com.vn/xml/tygiavang.xml
```

The official SJC endpoint may be Cloudflare-challenged depending on the runtime environment. If it fails, switch to either:

```text
CANONICAL_SOURCE=webgia_sjc
```

or:

```text
CANONICAL_SOURCE=pnj_edge
```
