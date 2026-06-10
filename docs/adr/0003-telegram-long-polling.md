# Telegram long polling

Use Telegram long polling for MVP command handling instead of webhooks. A personal one-process bot can poll Telegram, run the hourly watcher, and persist to SQLite without public callback routing, TLS setup, or host-specific webhook configuration.
