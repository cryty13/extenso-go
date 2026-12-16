# Contributing to extenso-go

Thanks for wanting to help. Issues and pull requests are welcome, in English or Portuguese.

[Português](CONTRIBUTING.pt-BR.md)

## How it works

1. Fork the repository and create a branch for your change.
2. Make the change, with tests.
3. Open a pull request against `main`.

Every pull request runs the CI (`go vet` and the tests) and needs the maintainer's approval before it is merged. For anything larger than a fix, open an issue first so we can agree on the approach before you write the code.

## Before you open a pull request

```bash
gofmt -l .          # must print nothing
go vet ./...
go test -race ./...
```

If you touched parsing or number formatting, also run the fuzz test for a while:

```bash
go test -fuzz FuzzRoundTrip -fuzztime 30s .
```

## What a good pull request looks like

- **One subject per pull request.** A fix and a new feature go in separate ones.
- **Tests come with the change.** The package is at 100% statement coverage; please keep it there.
- **No new dependencies.** The package uses only the standard library, on purpose.
- **Exported names in English, doc comments in Portuguese**, like the rest of the code.
- **An example for new public functions**, in `example_test.go`. Examples run as tests and show up in the documentation.
- **No `float64` for money.** Amounts come in as integer cents or as text. A pull request that adds a `float64` API will not be merged.
- **Language rules need a source.** If you change how something is spelled out, link a grammar, a dictionary or an official style guide in the pull request. "It sounds better" is not enough, because both forms are often in use.
- **New cases go in the test tables**, one line each, next to the similar ones.

## Reporting a bug

Open an issue with what you called, what you got and what you expected. For a spelling problem, the number and the text you expected are enough, for example: `Number(1100)` returned "mil cem", expected "mil e cem".

## License

By contributing, you agree that your contribution is released under the [MIT license](LICENSE).
