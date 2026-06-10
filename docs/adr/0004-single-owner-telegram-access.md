# Single-owner Telegram access

Restrict the Telegram bot to one configured owner chat ID. Because this is a personal tracker whose commands can change watcher settings and thresholds, the bot should ignore every Telegram chat except `TELEGRAM_OWNER_CHAT_ID` rather than relying only on the bot token being private.
