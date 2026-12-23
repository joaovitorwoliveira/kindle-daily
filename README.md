# kindle-daily

A daily AI and engineering newspaper for Kindle, built in Go.

It collects news from five feeds, fetches the full articles, and stores everything in SQLite. An AI model reads them with your profile in mind, chooses up to 4 stories a day, and summarizes them. The result is *The Morning News*: an EPUB with a cover for each day of the week, a front page, and one summary per story. It can email the edition to your Kindle, and the original links to you. It can do all of this by itself every morning.

![The cover, the front page, and a story](docs/preview.png)

## Run it

You need Git and Docker with Compose. You do not need Go.

```sh
git clone https://github.com/joaovitorwoliveira/kindle-daily.git
cd kindle-daily
docker compose run --rm kindle-daily collect
docker compose run --rm kindle-daily preview
```

This downloads the news and lists it. To create an edition, set up the AI next.

The first command builds the image, so it takes longer. After you update or change the code, run `docker compose build`.

The database is in a Docker volume, so it stays when a container is removed. `docker compose down --volumes` deletes it.

### Set up the AI

`curate` uses your own subscription through the official command-line programs, so it needs no API key. It asks Gemini Neon through [Antigravity](https://antigravity.google/docs) first, which needs a paid Google AI plan. If that fails, it asks Claude Sonnet through [Claude Code](https://code.claude.com/docs), which needs a paid Claude plan. One of the two is enough.

1. Create your reader profile and edit it. Git ignores this file.

   ```sh
   cp config/profile.example.md config/profile.md
   ```

2. Sign in to Antigravity. The login stays in a Docker volume.

   ```sh
   docker compose run --rm --entrypoint agy kindle-daily login --no-browser
   ```

3. Create a token for Claude Code. Save it in a file named `.env` as `CLAUDE_CODE_OAUTH_TOKEN=your-token`. Git ignores this file too.

   ```sh
   docker compose run --rm --entrypoint claude kindle-daily setup-token
   ```

4. Choose and summarize the news of the day, then create the edition.

   ```sh
   docker compose run --rm kindle-daily curate
   docker compose run --rm kindle-daily epub
   ```

The edition appears in the `editions` folder. You can send it to your Kindle with [Send to Kindle](https://www.amazon.com/sendtokindle).

The article texts and your profile are sent to Google or Anthropic. Check the privacy settings of your account and the terms of each program. Each run counts toward the limits of your plan. The program does not pass paid API keys to them and turns off the use of Google AI credits.

### Set up the email

`send` emails the EPUB to your Kindle, and the headlines with links to the original articles to you. These steps use Gmail. Another provider works if it supports STARTTLS and a password: set `KINDLE_DAILY_SMTP_SERVER` to its `host:port`.

1. Turn on 2-Step Verification in your Google account, then create an [app password](https://support.google.com/mail/answer/185833). It gives access to your mail, so keep it private. You can revoke it at any time.

2. In your Amazon account, open **Manage Your Content and Devices**, then **Preferences**, then **Personal Document Settings**. Copy the email address of your Kindle, and add your Gmail address to the approved senders.

3. Add these lines to the `.env` file, which Git ignores:

   ```sh
   KINDLE_DAILY_SMTP_ADDRESS=you@gmail.com
   KINDLE_DAILY_SMTP_PASSWORD=your-app-password
   KINDLE_DAILY_KINDLE_ADDRESS=your-kindle@kindle.com
   ```

   The links go to the same Gmail address. To use another one, set `KINDLE_DAILY_READER_ADDRESS`.

4. Send the edition.

   ```sh
   docker compose run --rm kindle-daily send
   ```

"Sent" means that your email provider accepted the message. If the edition does not reach the Kindle, look for an email from Amazon, which may ask you to confirm the sender.

### Get it every morning

Set up the AI and the email first. The computer must be on at that time, so a small server is a good place for it.

1. Add your [time zone](https://en.wikipedia.org/wiki/List_of_tz_database_time_zones) and the start time to the `.env` file. Start about 15 minutes before you want to read. Without these lines, it starts at 06:45 UTC.

   ```sh
   TZ=America/Sao_Paulo
   KINDLE_DAILY_TIME=06:45
   ```

2. Try the whole process once. This sends a real edition.

   ```sh
   docker compose run --rm kindle-daily daily
   ```

3. Start the daily job. It also starts again when Docker starts.

   ```sh
   docker compose up -d
   ```

`docker compose logs` shows the time of the next edition and the result of the last ones. `docker compose down` stops the job and keeps your data. After you change `.env` or update the code, run `docker compose up -d --build`.

### Run it with Go

With Go 1.27.5 or later, you can run it without Docker:

```sh
go run ./cmd/kindle-daily collect
go run ./cmd/kindle-daily curate
go run ./cmd/kindle-daily epub
```

This uses its own database, separate from the one in Docker. For `curate`, install `agy` or `claude` and sign in on your computer. Only Docker Compose reads the `.env` file, so for `send` set the variables in your shell.

### Commands

- `collect` downloads the feeds and saves stories from the last 7 days. When a feed has only a summary, it also fetches the original page and saves the article. If you run it again, it adds only what is new.
- `curate` scores the stories from the day before the last collection, keeps up to 4 with a score of 7 or more, and summarizes them. It shows the reason for every choice. If you run it again, it reuses what is ready and retries only what failed. A change in your profile applies only to stories without a score.
- `preview` reads the database and never uses the network.
- `epub` creates `the-morning-news-YYYY-MM-DD.epub` with the stories that `curate` chose for the last collection, best first. It never uses the network or the AI. If no story was chosen, it creates no file. If you run it again, it replaces the file with the same date.
- `send` emails the edition from the last collection. It does not need `epub` first. Each edition goes only once to the Kindle and once to your email, and a new run retries only what failed. `send -again` sends both again.
- `daily` runs `collect`, `curate`, and `send`. It tries each step up to 3 times, 5 minutes apart. If some summaries still fail, it sends the stories that are ready.
- `daily -at HH:MM` keeps running and does this every day at that time. It does not make up for a day when it was off at that time.
- `-days N` changes the window of `collect`, `curate`, and `preview`. The default is 1 for `curate` and 7 for the others.
- `KINDLE_DAILY_DB` sets the database path. The default is `kindle-daily.db` in the current directory. The Docker image already sets it to a file in the volume.
- `KINDLE_DAILY_EDITIONS` sets the folder for the EPUB files. The default is `editions`.
- `KINDLE_DAILY_PROFILE` sets the path of the reader profile. The default is `config/profile.md`.
- `KINDLE_DAILY_GEMINI_MODEL` and `KINDLE_DAILY_CLAUDE_MODEL` change the models. The defaults are `gemini-4-neon-medium` and `claude-sonnet-5-6`.

`collect` exits with an error only when every source fails or the database cannot be written. A page that fails is reported and tried again in the next collections, up to 3 times in total.

## Sources

OpenAI News, the Google AI blog, the GitHub blog, Engineering at Meta, and The Decoder. The list is in `internal/feed/feed.go`.

## How it is organized

| Package | Responsibility |
| --- | --- |
| `cmd/kindle-daily` | Reads the command and prints the results |
| `internal/ai` | Asks Antigravity, then Claude Code if it fails |
| `internal/article` | Extracts the article from a page with [go-readability](https://codeberg.org/readeck/go-readability) |
| `internal/collect` | Runs up to 3 downloads at once and finds repeated links |
| `internal/curate` | Chooses the stories and checks the summaries |
| `internal/download` | Downloads a page or feed, up to 10 MB |
| `internal/epub` | Writes the EPUB file with the covers and the design |
| `internal/feed` | Reads RSS |
| `internal/mail` | Writes the messages and sends them through SMTP |
| `internal/mailtest` | A local mail server for the tests |
| `internal/schedule` | Waits for the time of day and retries failed steps |
| `internal/store` | Saves and queries SQLite |

A story is one row in `items`, identified by its normalized link. Each source that carried it is a row in `occurrences`, with the original title, link, and text. The outcome of each feed download is a row in `fetches`. Each fetched page is a row in `articles`, with the clean HTML of the article, or the reason it is missing. The score and reason for each story are in `reviews`, and the finished texts are in `summaries`. Each successful email is a row in `deliveries`.

Each story has a label for the text its feed provides: `empty`, `headline` (1 to 99 words), or `full` (100 words or more).

## Test it

```sh
go vet ./...
go test -race ./...
```

The tests use invented feeds, pages, and AI answers, and a local mail server. They need no internet access and no subscription, and send no real email. The race detector needs a C compiler.

To also check the EPUB with [EPUBCheck](https://github.com/w3c/epubcheck), which needs Java, set `EPUBCHECK_JAR` to the path of `epubcheck.jar`. CI always does this.
