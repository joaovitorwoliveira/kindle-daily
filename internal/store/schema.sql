CREATE TABLE IF NOT EXISTS items (
    id            INTEGER PRIMARY KEY,
    url_key       TEXT NOT NULL UNIQUE,
    first_seen_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS occurrences (
    id           INTEGER PRIMARY KEY,
    item_id      INTEGER NOT NULL REFERENCES items (id),
    source       TEXT NOT NULL,
    title        TEXT NOT NULL,
    url          TEXT NOT NULL,
    text         TEXT NOT NULL,
    text_kind    TEXT NOT NULL CHECK (text_kind IN ('empty', 'headline', 'full')),
    published_at TEXT,
    collected_at TEXT NOT NULL,
    UNIQUE (item_id, source)
);

CREATE TABLE IF NOT EXISTS fetches (
    id            INTEGER PRIMARY KEY,
    run_at        TEXT NOT NULL,
    source        TEXT NOT NULL,
    error         TEXT, -- NULL means the fetch worked
    new_items     INTEGER NOT NULL,
    repeated      INTEGER NOT NULL,
    out_of_window INTEGER NOT NULL,
    invalid       INTEGER NOT NULL,
    UNIQUE (run_at, source)
);
