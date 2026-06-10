# SQLite-first persistence

Use SQLite as the first persistence layer for the personal assets tracker, with the database file stored on persistent deployment storage such as a Railway volume. This keeps the bot dependency-light and easy to run locally, while preserving the option to migrate to Postgres later if the selected free host cannot provide durable file storage.
