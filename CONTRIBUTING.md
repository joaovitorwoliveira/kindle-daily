# Contributing

Bug reports, ideas, and code are welcome. Write them in English, so that more people can follow.

## Report a problem or suggest an improvement

Look in the [open issues](https://github.com/joaovitorwoliveira/kindle-daily/issues) first. If yours is not there, [open one](https://github.com/joaovitorwoliveira/kindle-daily/issues/new/choose) and fill in the form.

Issues are public. Remove email addresses, tokens, and anything private before you paste a log. If you find a security problem, do not open an issue: [report it in private](https://github.com/joaovitorwoliveira/kindle-daily/security/advisories/new).

## Change the code

For a small fix, open a pull request directly. For a new feature or setting, open an issue first, so that we agree on the idea before you spend time on it.

1. Fork the repository and create a branch from `main`.
2. Make the change, with its tests. The README explains [how the code is organized](README.md#how-it-is-organized).
3. Run the checks. They need Go, but no AI plan, email, or internet access after the libraries are downloaded.

   ```sh
   gofmt -l .
   go vet ./...
   go test ./...
   ```

4. Open a pull request to `main` and fill in the template. The same checks run on GitHub, with the race detector, EPUBCheck, and a Docker build.

## What we look for

- **One purpose for each pull request.** About 10 files of code is a good limit, without documentation.
- **Small commits.** Each one builds and passes the tests.
- **Clear names instead of comments** in Go, tests, and SQL.
- **Easy to set up.** A new setting is optional, has a good default, and appears in the example file and in the README.
- **Few libraries.** Say why a new one is worth it.
- **Invented data in tests.** No real articles, emails, or accounts.

To add a language, you only need to translate one file. See [Make it yours](README.md#make-it-yours).

By contributing, you agree that your work uses the [MIT License](LICENSE).

## Versions

Versions follow [Semantic Versioning](https://semver.org). What counts is the effect on people who already use the newspaper, not the size of the change. A maintainer gives each pull request one label:

| Label | Use it when | Next version after 1.0.0 |
| --- | --- | --- |
| `patch` | It corrects a problem | 1.0.1 |
| `minor` | It adds something, and current settings still work | 1.1.0 |
| `major` | People must change something when they update, such as a setting | 2.0.0 |
| `skip-release` | It changes nothing for people who use it, such as documentation or checks | No new version |

If your change needs new settings or commands from people who update, say so in the pull request.

After each merge, GitHub updates a draft on the [releases page](https://github.com/joaovitorwoliveira/kindle-daily/releases) with the next version and the list of changes. Only maintainers see the draft. The highest label decides the version, and a change without a label counts as `patch`. The version comes out only when one of them publishes it.

If a label was wrong, correct it on the pull request and run the **Release draft** workflow on the Actions page.
