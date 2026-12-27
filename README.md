# kindle-daily

**Your own morning newspaper, on your Kindle.** You choose the subjects and the sites. Every day, an AI model picks the best stories and summarizes them, and a short newspaper arrives on your Kindle, ready to read with your coffee.

![The cover, the front page, and a story](docs/preview.png)

- **About anything:** it comes ready for AI and engineering news. [Two files](#make-it-yours) turn it into a newspaper about fashion, football, or anything else.
- **In your language:** English, Spanish, or Brazilian Portuguese, even when the sources are in another one.
- **Learn a little every day:** a subject you choose, such as system design, can keep a place in every edition.
- **Short on purpose:** up to 4 stories a day, unless you change it. The links to the full articles go to your email.
- **Yours:** it runs on your computer or server, with the AI plan you already pay for.

**Start here:** [see how it works](#how-it-works), [set it up with an AI agent](#set-it-up-with-an-ai-agent), or [run it yourself](#run-it).

## How it works

![The daily job collects news from sites and blogs, chooses the best stories, summarizes them, and sends the newspaper to the Kindle and the links by email](docs/how-it-works.png)

1. **Collect:** it reads the feeds of the sites and blogs you list, and fetches the full article when a feed has only a summary.
2. **Choose:** the AI scores each new story against your profile. Only the best ones enter the newspaper, and it avoids filling the day with a single subject. On a weak day, good stories from the last 7 days that did not fit before fill the free places.
3. **Summarize:** the AI writes a short text from each full article, so you can follow the story without opening it.
4. **Send:** the program builds the EPUB and emails it to your Kindle. You get a second email with the links to the original articles.

Every step saves its work in a SQLite database. If something fails, the next run continues from there.

To change the drawing, open [`how-it-works.excalidraw`](docs/how-it-works.excalidraw) in [Excalidraw](https://excalidraw.com) and export it again as PNG.

## Set it up with an AI agent

You can ask a coding agent, such as Claude Code, to set up your newspaper. Give it the link to this repository and say: "Set up this newspaper for me. Follow the instructions for agents in the README."

<details>
<summary><strong>Instructions for agents</strong></summary>

Your goal is a newspaper about what this person likes, running every morning on their computer or server. Do the work yourself and ask only what you cannot find out.

**Rules**

- Never ask for a password, token, or authorization code in the chat. The person types them in their own terminal or in `.env`.
- Do not print `.env`. `docker compose config` also shows its values. To see which settings exist, run `cut -d= -f1 .env`.
- Never commit `.env`, the two files the person changes (`config/newspaper.toml` and `config/profile.md`), or a database. Git already ignores them. Do not change the example files.
- `send` and `daily` send real emails. Ask before the first one.
- `docker compose down --volumes` deletes the news and the AI login. Do not run it unless the person asks for that.

**1. Ask the person**

- What do you want to read about? What is interesting only when it is big news? What do you never want to see?
- Which sites or blogs do you already like?
- In which language do you want to read it: English, Spanish, or Brazilian Portuguese?
- What is the name of the newspaper? How many minutes do you want to read each day?
- Which AI plans do you pay for: Google AI, Claude, or ChatGPT? One is enough. If more than one, which should do the work, and which should be the reserve?
- Where will it run? The computer must be on at the time of the edition.
- What time do you want to read it, and in which time zone?

**2. Clone and check**

Check that Git and Docker with Compose work on the computer that will run it. Then clone the repository. Do not build yet: the image downloads only the AI programs listed in `config/newspaper.toml`.

**3. Write the two files**

- `config/newspaper.toml`: copy `config/newspaper.example.toml`, then set the name, the language, the `[[ai]]` list, and the sources. List only the plans the person has, with the main one first. Find the RSS or Atom feed of each site and suggest others that match the answers. Aim for at least 8 sources that publish full articles, so that most days have enough good stories. If the person wants to learn about one subject every day, set `every_day`. If the person wants only one story about it, also set `every_day_max = 1`. About 230 words take one minute to read, so choose `max_stories`, `lead_words`, and `story_words` to fit the reading time.
- `config/profile.md`: copy `config/profile.example.md` and rewrite it with the answers. Show it to the person.

Run `docker compose build`, then `docker compose run --rm kindle-daily collect`. This is the real test of a feed: some sites refuse `curl` or a browser name but accept this program. Replace any source that fails, then run it again. If a site the person likes has no feed, tell them and suggest another.

**4. Set up the AI**

Follow [Set up the AI](#set-up-the-ai), only for the AIs in the list. The person runs the sign-in commands in their own terminal, because they are interactive. For Antigravity and Codex, these show if it worked:

```sh
docker compose run --rm --entrypoint agy kindle-daily login --status
docker compose run --rm --entrypoint codex kindle-daily login status
```

**5. Create a first edition**

Run `curate`, then `epub`. Show the person which stories were chosen and why, and where the file is in `editions`. Adjust the sources and the profile if they do not like the result. The stories of today keep their scores, so the changes apply from the next edition.

**6. Set up the email**

Follow [Set up the email](#set-up-the-email). The person creates the app password, approves the sender at Amazon, and fills in `.env`. Create the file for them with empty values, and run `chmod 600 .env`. After they agree, run `send` and ask if the newspaper reached the Kindle.

**7. Turn it on**

Set `TZ` and `KINDLE_DAILY_TIME` in `.env`, about 15 minutes before the reading time. Run `docker compose up -d`, then `docker compose logs`. Check that "Next edition" shows the right day, time, and time zone.

On a server, do every step there. Copying only the code leaves behind the login, `.env`, and the two files in `config`. The program opens no ports, so it needs no domain or firewall rule. Check that Docker starts with the server.

**8. Report**

Tell the person the time of the next edition, the sources, how to see the logs, how to stop it, how to [update it](#update-it), and anything you could not test.

</details>

## Run it

You need Git and Docker with Compose. You do not need Go.

```sh
git clone https://github.com/joaovitorwoliveira/kindle-daily.git
cd kindle-daily
cp config/newspaper.example.toml config/newspaper.toml
docker compose run --rm kindle-daily collect
docker compose run --rm kindle-daily preview
```

This downloads the news and lists it. To create an edition, set up the AI next.

The first `docker compose` command builds the image, so it takes longer. After you change the code, run `docker compose build`.

The database is in a Docker volume, so it stays when a container is removed. `docker compose down --volumes` deletes it.

### Make it yours

Two files in the `config` folder define your newspaper. Each one starts as a copy of an example, and Git ignores your copies:

| File | What it sets |
| --- | --- |
| `newspaper.toml`, from `newspaper.example.toml` | The name, the language, the number of stories, the length of the summaries, your AI plans, and the sources |
| `profile.md`, from `profile.example.md` | What you like to read, in your own words. The AI chooses the stories and names the sections from it |

This `newspaper.toml` makes a fashion newspaper:

```toml
name = "Fashion Daily"
language = "en"
max_stories = 3
lead_words = 300
story_words = 200

[[ai]]
use = "claude"

[[sources]]
name = "Fashionista"
feed = "https://fashionista.com/.rss/excerpt/"

[[sources]]
name = "WWD"
feed = "https://wwd.com/feed/"
```

- `language` can be `en` (English), `es` (Spanish), or `pt-BR` (Brazilian Portuguese). The default is `en`. The AI writes in this language, whatever the language of the sources. Stories that are already summarized do not change, so the new language starts with the next edition.
- To add a language, copy a file in [`internal/language/files`](internal/language/files), name it with the [language code](https://www.w3.org/International/articles/language-tags/), and translate the texts. Then run `docker compose build`. The cover font has only the Latin and Cyrillic alphabets.
- `[[ai]]` says which AI plan to use. See [Set up the AI](#set-up-the-ai).
- Each source needs an RSS or Atom feed. To find one, search the web for the name of the site and "RSS".
- `every_day = "System Design"` keeps one place in every edition for the best story about that subject. It can be new or from the last 7 days. If no story about it has a score of 7 or more, the place goes to another subject. Write the name in the language of the newspaper, and choose sources that publish about it. It is optional.
- `every_day_max = 1` is the most stories about the `every_day` subject in one edition. Without it, good stories about that subject can also take the other places. It is optional.
- `max_diagrams = 2` puts up to 2 diagrams of the original article in each summary, when they help to explain it. It is optional, goes from 0 to 4, and is off by default. The AI chooses them from the text around each image, and does not see the image. Photos, square ads, tall images, and images less than 600 pixels wide are left out, but the filter is not perfect. The images belong to their authors, so use this only in a newspaper for yourself.
- `lead_words` is for the first story and `story_words` is for the others. Short articles get shorter summaries.
- `max_stories`, `lead_words`, and `story_words` are optional. The defaults are 4, 650, and 450.
- The name can have up to 40 characters, in the Latin or Cyrillic alphabet. The program draws it on the cover.
- A mistake in the file, such as a misspelled setting, stops the program with a message that says what to fix.

Run `collect` to test your sources: it shows a result for each one. If the daily job is already running, run `docker compose restart` after you change `newspaper.toml`. If you changed the `[[ai]]` list, run `docker compose up -d --build` instead.

Passwords and email addresses never go in these files. They go in `.env`, as explained below.

### Set up the AI

`curate` uses the AI plan you already pay for, through its official command-line program, so it needs no API key. One plan is enough:

| `use` | Program | Plan | Default model |
| --- | --- | --- | --- |
| `antigravity` | [Antigravity](https://antigravity.google/docs) | Paid Google AI plan | `gemini-4-neon-medium` |
| `claude` | [Claude Code](https://code.claude.com/docs) | Paid Claude plan | `claude-sonnet-5-6` |
| `codex` | [Codex](https://developers.openai.com/codex) | ChatGPT plan | `gpt-6.2-sol` |

1. List your plans in `config/newspaper.toml`. The first one does the work. The next ones are the reserve: they enter only if it fails. With one plan, keep only one `[[ai]]`.

   ```toml
   [[ai]]
   use = "antigravity"

   [[ai]]
   use = "claude"
   ```

   To use another model, add a line such as `model = "claude-sonnet-5-6"` below `use`.

2. Build the image. It downloads only the programs in your list, so do this again when you add or remove an AI.

   ```sh
   docker compose build
   ```

3. Create your reader profile and edit it. Git ignores this file.

   ```sh
   cp config/profile.example.md config/profile.md
   ```

4. If you use Antigravity, sign in. The login stays in a Docker volume.

   ```sh
   docker compose run --rm --entrypoint agy kindle-daily login --no-browser
   ```

5. If you use Claude, create a token. Save it in a file named `.env` as `CLAUDE_CODE_OAUTH_TOKEN=your-token`. Git ignores this file too.

   ```sh
   docker compose run --rm --entrypoint claude kindle-daily setup-token
   ```

6. If you use Codex, sign in with your ChatGPT account. The command shows a link and a code. If ChatGPT refuses the code, turn on device code login in its security settings, then try again. The login stays in a Docker volume.

   ```sh
   docker compose run --rm --entrypoint codex kindle-daily login --device-auth
   ```

   OpenAI [recommends API keys](https://developers.openai.com/codex/noninteractive) for automated jobs. This project uses your plan instead, so check if that suits you.

7. Choose and summarize the news of the day, then create the edition.

   ```sh
   docker compose run --rm kindle-daily curate
   docker compose run --rm kindle-daily epub
   ```

The edition appears in the `editions` folder. You can send it to your Kindle with [Send to Kindle](https://www.amazon.com/sendtokindle).

The article texts and your profile are sent to the company of each AI in your list that is asked: Google, Anthropic, or OpenAI. Check the privacy settings of your account and the terms of each program. Each run counts toward the limits of your plan. The program does not pass paid API keys to the AI programs and turns off the use of Google AI credits.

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

If something fails, such as an expired AI login, you get an email that says what went wrong. It cannot warn you when the email itself does not work or the computer is off.

`docker compose logs` shows the time of the next edition and the result of the last ones. `docker compose down` stops the job and keeps your data. After you change `.env`, run `docker compose up -d`.

### Update it

The [releases page](https://github.com/joaovitorwoliveira/kindle-daily/releases) says what changed in each version.

```sh
git pull
docker compose up -d --build
```

The second command also starts the daily job. If you did not turn it on yet, run `docker compose build` instead.

Your settings, your news, and your logins stay as they are. New settings are optional and appear in `config/newspaper.example.toml`.

### Run it with Go

With Go 1.27.5 or later, you can run it without Docker. Copy the two example files first, as in [Make it yours](#make-it-yours):

```sh
go run ./cmd/kindle-daily collect
go run ./cmd/kindle-daily curate
go run ./cmd/kindle-daily epub
```

This uses its own database, separate from the one in Docker. For `curate`, install the programs of the AIs in your list (`agy` for Antigravity, `claude` for Claude, `codex` for Codex) and sign in on your computer. Only Docker Compose reads the `.env` file, so for `send` set the variables in your shell.

### Commands

The usual order is `collect`, `curate`, `epub`, and `send`. `daily` does all of it.

<details>
<summary><strong>All commands and settings</strong></summary>

- `collect` downloads the feeds and saves stories from the last 7 days. When a feed has only a summary, it also fetches the original page and saves the article. If you run it again, it adds only what is new.
- `curate` scores the stories from the last 7 days, keeps up to `max_stories` with a score of 7 or more, and summarizes them. Stories from the day before the last collection come first, and earlier ones that were not published fill the free places. A story with a score under 7 is not scored again on another day, so the first edition uses more of your AI plan than the next ones. Each story already chosen from a section takes one point from the next ones in that section, so one subject does not fill the newspaper. It shows the reason for every choice. If you run it again, it reuses what is ready and retries only what failed. A change in your profile applies from the next edition, but it does not bring back stories that had a score under 7.
- `ai` lists the AIs in your settings. The Docker build uses it to know what to download.
- `preview` reads the database and never uses the network.
- `epub` creates a file such as `the-morning-news-2026-12-23.epub`, named after your newspaper, with the stories that `curate` chose for the last collection, best first. It never uses the network or the AI. If no story was chosen, it creates no file. If you run it again, it replaces the file with the same date.
- `send` emails the edition from the last collection. It does not need `epub` first. Each edition goes only once to the Kindle and once to your email, and a new run retries only what failed. `send -again` sends both again.
- `daily` runs `collect`, `curate`, and `send`. It tries each step up to 3 times, 5 minutes apart. If some summaries still fail, it sends the stories that are ready.
- `daily -at HH:MM` keeps running and does this every day at that time. It does not make up for a day when it was off at that time. When a step still fails after the last try, it emails the reason to you.
- `-days N` changes the window of `collect`, `curate`, and `preview`. The default is 7. For `curate`, it is the age of the stories that come first, and the default is 1.
- `KINDLE_DAILY_DB` sets the database path. The default is `kindle-daily.db` in the current directory. The Docker image already sets it to a file in the volume.
- `KINDLE_DAILY_EDITIONS` sets the folder for the EPUB files. The default is `editions`.
- `KINDLE_DAILY_CONFIG` sets the path of the newspaper settings. The default is `config/newspaper.toml`.
- `KINDLE_DAILY_PROFILE` sets the path of the reader profile. The default is `config/profile.md`.

`collect` exits with an error only when every source fails or the database cannot be written. A page that fails is reported and tried again in the next collections, up to 3 times in total.

</details>

## How it looks

The newspaper is made for an e-ink screen: black ink, thin lines, and no color, icons, or links to the web. The sun on the cover rises a little more each day, from Monday to Sunday.

![The seven covers, one for each day of the week](docs/covers.png)

| Part | Style | Where to change it |
| --- | --- | --- |
| Cover drawing | One image for each day, 1600 × 2560 pixels | `internal/epub/assets/covers` |
| Name on the cover | Playfair Display ExtraBold, drawn by the program | `internal/epub/cover.go` |
| Front page | The name between lines, then the stories, with the first one larger | `internal/epub/templates/front.xhtml` |
| Story | Section, headline, one sentence in italics, source and reading time, then the text | `internal/epub/templates/story.xhtml` |
| Diagram | In shades of gray and as wide as the text, with the name of the source below. Images without text, such as logos, and diagrams with letters too small for the Kindle are left out | `internal/epub/templates/story.xhtml` |
| Text | The font and size the reader chose on the Kindle, justified, with indented paragraphs | `internal/epub/assets/style.css` |
| Email | The headlines with links to the original articles | `internal/mail/digest.html` |

To change only the name, edit `newspaper.toml`. Other changes need a new build: `docker compose build`.

## How it is organized

| Package | Responsibility |
| --- | --- |
| `cmd/kindle-daily` | Reads the command and prints the results |
| `internal/ai` | Asks the AIs in your list, in order, until one answers |
| `internal/article` | Extracts the article from a page with [go-readability](https://codeberg.org/readeck/go-readability) |
| `internal/collect` | Runs up to 3 downloads at once and finds repeated links |
| `internal/config` | Reads and checks `newspaper.toml` |
| `internal/curate` | Chooses the stories and checks the summaries |
| `internal/diagram` | Finds the images of an article and prepares the readable ones for the Kindle |
| `internal/download` | Downloads a page or feed, up to 10 MB |
| `internal/epub` | Writes the EPUB file and draws the name on the cover |
| `internal/feed` | Reads RSS and Atom |
| `internal/mail` | Writes the messages and sends them through SMTP |
| `internal/mailtest` | A local mail server for the tests |
| `internal/schedule` | Waits for the time of day and retries failed steps |
| `internal/store` | Saves and queries SQLite |

A story is one row in `items`, identified by its normalized link. Each source that carried it is a row in `occurrences`, with the original title, link, and text. The outcome of each feed download is a row in `fetches`. Each fetched page is a row in `articles`, with the clean HTML of the article, or the reason it is missing. The score and reason for each story are in `reviews`, and the finished texts are in `summaries`, with their images in `diagrams`. Each successful email is a row in `deliveries`.

Each story has a label for the text its feed provides: `empty`, `headline` (1 to 99 words), or `full` (100 words or more).

## Test it

```sh
go vet ./...
go test -race ./...
```

The tests use invented feeds, pages, and AI answers, and a local mail server. They need no internet access and no subscription, and send no real email. The race detector needs a C compiler.

To also check the EPUB with [EPUBCheck](https://github.com/w3c/epubcheck), which needs Java, set `EPUBCHECK_JAR` to the path of `epubcheck.jar`. CI always does this.

## Get help or contribute

If something does not work or you have an idea, [open an issue](https://github.com/joaovitorwoliveira/kindle-daily/issues/new/choose) and fill in the form. Issues are public, so remove email addresses and anything private from a log. Never paste your `.env` file.

To change the code, read [how to contribute](CONTRIBUTING.md).

## License

The project uses the [MIT License](LICENSE): you can use, copy, change, and share it if you keep the copyright and license notice.

The cover font, [Playfair Display](https://github.com/clauseggers/Playfair), has its own license, the [SIL Open Font License](internal/epub/assets/fonts/OFL.txt).
