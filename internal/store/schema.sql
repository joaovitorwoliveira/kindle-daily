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
    error         TEXT,
    new_items     INTEGER NOT NULL,
    repeated      INTEGER NOT NULL,
    out_of_window INTEGER NOT NULL,
    invalid       INTEGER NOT NULL,
    UNIQUE (run_at, source)
);

CREATE TABLE IF NOT EXISTS articles (
    item_id    INTEGER PRIMARY KEY REFERENCES items (id),
    status     TEXT NOT NULL CHECK (status IN ('saved', 'too_short', 'failed')),
    html       TEXT,
    words      INTEGER NOT NULL,
    error      TEXT,
    attempts   INTEGER NOT NULL,
    fetched_at TEXT NOT NULL,
    CHECK ((status = 'saved') = (html IS NOT NULL)),
    CHECK ((status = 'failed') = (error IS NOT NULL))
);

CREATE TABLE IF NOT EXISTS reviews (
    edition TEXT NOT NULL,
    item_id INTEGER NOT NULL REFERENCES items (id),
    score   INTEGER NOT NULL CHECK (score BETWEEN 0 AND 10),
    reason  TEXT NOT NULL,
    section TEXT NOT NULL,
    event   TEXT NOT NULL,
    model   TEXT NOT NULL,
    PRIMARY KEY (edition, item_id)
);

CREATE TABLE IF NOT EXISTS summaries (
    item_id  INTEGER PRIMARY KEY REFERENCES items (id),
    edition  TEXT NOT NULL,
    headline TEXT NOT NULL,
    deck     TEXT NOT NULL,
    body     TEXT NOT NULL,
    words    INTEGER NOT NULL,
    model    TEXT NOT NULL,
    tokens   INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS diagrams (
    item_id         INTEGER NOT NULL REFERENCES summaries (item_id),
    position        INTEGER NOT NULL,
    after_paragraph INTEGER NOT NULL,
    description     TEXT NOT NULL,
    png             BLOB NOT NULL,
    PRIMARY KEY (item_id, position)
);

CREATE TABLE IF NOT EXISTS deliveries (
    edition TEXT NOT NULL,
    target  TEXT NOT NULL CHECK (target IN ('kindle', 'email')),
    sent_at TEXT NOT NULL,
    PRIMARY KEY (edition, target)
);
