# kindle-daily

A daily AI and engineering newspaper for Kindle, built in Go.

This first stage collects news from four feeds, stores it in SQLite, and prints a preview that works offline. AI summaries, EPUB files, and delivery to the Kindle come later.

## Run it

You need Go 1.27.5 or later.

```sh
go run ./cmd/kindle-daily collect
go run ./cmd/kindle-daily preview
```

- `collect` downloads the feeds and saves stories from the last 7 days. If you run it again, it adds only what is new.
- `preview` reads the database and never uses the network.
- `-days N` changes the window of either command.
- `KINDLE_DAILY_DB` sets the database path. The default is `kindle-daily.db` in the current directory.

`collect` exits with an error only when every source fails or the database cannot be written.

## Sources

OpenAI News, the Google AI blog, the GitHub blog, and Engineering at Meta. The list is in `internal/feed/feed.go`.

## How it is organized

| Package | Responsibility |
| --- | --- |
| `cmd/kindle-daily` | Reads the command and prints the results |
| `internal/collect` | Runs up to 3 downloads at once and finds repeated links |
| `internal/feed` | Downloads and parses RSS |
| `internal/store` | Saves and queries SQLite |

A story is one row in `items`, identified by its normalized link. Each source that carried it is a row in `occurrences`, with the original title, link, and text. The outcome of each download is a row in `fetches`.

Each story has a label for the text its feed provides: `empty`, `headline` (1 to 99 words), or `full` (100 words or more).

## Test it

```sh
go vet ./...
go test -race ./...
```

The tests use invented feeds and need no internet access. The race detector needs a C compiler.
