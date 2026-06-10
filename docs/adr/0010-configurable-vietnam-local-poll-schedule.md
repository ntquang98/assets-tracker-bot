# Configurable Vietnam-local poll schedule

Replace hourly polling with a configurable list of Vietnam-local poll times.

Vietnam gold prices normally update in a few daily windows rather than continuously. Polling after those windows reduces source traffic and keeps Telegram messages closer to useful market updates. The default schedule is:

```text
POLL_TIMES_VN=09:05,12:35,16:05
```

The scheduler always interprets these values in `Asia/Ho_Chi_Minh`. Startup fetch remains collection-only. Proactive movement alerts and buy signals are only evaluated during scheduled Polling Runs. Daily Summary is sent after the final configured poll time, with `last_summary_date` preventing duplicate proactive summaries after process restarts or repeated scheduler runs.

The schedule remains app configuration instead of hardcoded gold-specific logic so future assets can use different poll cadences.
