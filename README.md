# LongMorse-Text

External **Sample & Plain Text** plugin for [LongMorse](https://github.com/LongMorse/LongMorse).

## Features

- Serves public-domain browseable and searchable sample readings (`Gettysburg Address`, `Classic Poetry`, `CW Prosigns & Practice`, and Bécquer's Spanish `Rima LIII`) as eager (`acquisition: "download"`) standalone Library Works (`libraryEntry: true` on each standalone reading or individual poem) so explicit navigation controls and `autoAdvance` stay scoped inside the active Work and never cross between unrelated poems or works.
- Provides an isolated ES-module Web Worker (`/v1/client/worker.js`) supporting local `.txt` file imports, UTF-8 decoding, oversized plain-text splitting at paragraph boundaries, and explicit `<PROSIGN>` runs inside plain-text files.
- Declares a `showMarkers` presentation toggle (`scope: "global"`, `annotationType: "marker"`, `whenFalse: "hide"`).

## Build & Run

```sh
make test       # Run Go tests with coverage
make lint       # Run gofmt, go vet, and golangci-lint
make build      # Build static longmorse-text binary
make container  # Build localhost/longmorse-text:local image
make clean      # Remove built binary
```

Or run directly:

```sh
go run ./cmd/longmorse-text --listen 127.0.0.1:8081
```
