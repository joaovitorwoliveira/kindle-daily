# kindle-daily

A daily AI and engineering newspaper for Kindle, built in Go.

It collects news from four feeds, fetches the full articles, stores everything in SQLite, and creates an EPUB edition with the last day of news. AI summaries and delivery to the Kindle come later.

## Run it

You need Git and Docker with Compose. You do not need Go.

```sh
git clone https://github.com/joaovitorwoliveira/kindle-daily.git
cd kindle-daily
docker compose run --rm kindle-daily collect
docker compose run --rm kindle-daily epub
```

The edition appears in the `editions` folder. You can send it to your Kindle with [Send to Kindle](https://www.amazon.com/sendtokindle).

The first command builds the image, so it takes longer. After you update or change the code, run `docker compose build`.

The database is in a Docker volume, so it stays when a container is removed. `docker compose down --volumes` deletes it.

### Run it with Go

With Go 1.27.5 or later, you can run it without Docker:

```sh
go run ./cmd/kindle-daily collect
go run ./cmd/kindle-daily epub
```

This uses its own database, separate from the one in Docker.

### Commands

- `collect` downloads the feeds and saves stories from the last 7 days. When a feed has only a summary, it also fetches the original page and saves the article. If you run it again, it adds only what is new.
- `preview` reads the database and never uses the network.
- `epub` creates `kindle-daily-YYYY-MM-DD.epub` with the stories from the day before the last collection, grouped by source. It never uses the network. Each story has a short text from its feed and a link to the original. If you run it again, it replaces the file with the same date.
- `-days N` changes the window of any command. The default is 1 for `epub` and 7 for the others.
- `KINDLE_DAILY_DB` sets the database path. The default is `kindle-daily.db` in the current directory. The Docker image already sets it to a file in the volume.
- `KINDLE_DAILY_EDITIONS` sets the folder for the EPUB files. The default is `editions`.

`collect` exits with an error only when every source fails or the database cannot be written. A page that fails is reported and tried again in the next collections, up to 3 times in total.

## Sources

OpenAI News, the Google AI blog, the GitHub blog, Engineering at Meta, and The Decoder. The list is in `internal/feed/feed.go`.

## How it is organized

| Package | Responsibility |
| --- | --- |
| `cmd/kindle-daily` | Reads the command and prints the results |
| `internal/article` | Extracts the article from a page with [go-readability](https://codeberg.org/readeck/go-readability) |
| `internal/collect` | Runs up to 3 downloads at once and finds repeated links |
| `internal/download` | Downloads a page or feed, up to 10 MB |
| `internal/epub` | Writes the EPUB file |
| `internal/feed` | Reads RSS and shortens its texts |
| `internal/store` | Saves and queries SQLite |

A story is one row in `items`, identified by its normalized link. Each source that carried it is a row in `occurrences`, with the original title, link, and text. The outcome of each feed download is a row in `fetches`. Each fetched page is a row in `articles`, with the clean HTML of the article, or the reason it is missing.

Each story has a label for the text its feed provides: `empty`, `headline` (1 to 99 words), or `full` (100 words or more).

## Test it

```sh
go vet ./...
go test -race ./...
```

The tests use invented feeds and pages and need no internet access. The race detector needs a C compiler.

To also check the EPUB with [EPUBCheck](https://github.com/w3c/epubcheck), which needs Java, set `EPUBCHECK_JAR` to the path of `epubcheck.jar`. CI always does this.
