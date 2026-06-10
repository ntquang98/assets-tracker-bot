# Go backend

Use Go for the backend service that runs the Telegram bot, hourly watcher, source fetchers, and report generation endpoints or jobs. Go fits the dependency-light constraint because the MVP can rely mostly on the standard library for HTTP, scheduling, JSON, and concurrency, while adding only focused dependencies where unavoidable such as SQLite and HTML parsing.
