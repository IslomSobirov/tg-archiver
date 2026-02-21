# tg-archiver

A command-line tool that exports public Telegram channel content into structured JSON. It scrapes the channel's web preview (`t.me/s/`) — no bot token or admin access needed.

## Demo

![tg-archiver demo](demo.gif)

## Features

- Export messages from any **public** Telegram channel
- Filter by date range (`--from` / `--to`)
- Optionally download media files (photos, videos, documents)
- Concurrent media downloads with configurable worker count
- Structured JSON output with message text, dates, media URLs, and local file paths
- Graceful shutdown on `Ctrl+C`

## Requirements

- Go 1.21+

## Installation

```bash
# Clone the repository
git clone https://github.com/IslomSobirov/tg-archiver.git
cd tg-archiver

# Build the binary
make build

# Or install directly
go install github.com/IslomSobirov/tg-archiver@latest
```

## Usage

```bash
tg-archiver \
  --channel "durov" \
  --from 2024-01-01 \
  --to 2024-01-31 \
  --output ./output \
  --verbose
```

### With media download

```bash
tg-archiver \
  --channel "t.me/durov" \
  --from 2024-01-01 \
  --to 2024-01-31 \
  --output ./archive \
  --media \
  --workers 8 \
  --verbose
```

### Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--channel` | `-c` | *(required)* | Channel handle, `@handle`, or `t.me/` URL |
| `--from` | | *(required)* | Start date `YYYY-MM-DD` (inclusive) |
| `--to` | | *(required)* | End date `YYYY-MM-DD` (inclusive) |
| `--output` | `-o` | `./output` | Output directory |
| `--media` | | `false` | Download media files to `<output>/media/` |
| `--workers` | `-w` | `4` | Number of concurrent download workers |
| `--verbose` | `-v` | `false` | Print progress info to stderr |

The `--channel` flag accepts multiple formats:
- `durov`
- `@durov`
- `t.me/durov`
- `https://t.me/durov`

## Output

### JSON structure

The tool writes `output.json` to the output directory:

```json
{
  "channel": "durov",
  "from": "2024-01-01",
  "to": "2024-01-31",
  "exported_at": "2026-02-20T12:00:00Z",
  "total": 42,
  "messages": [
    {
      "id": 123,
      "date": "2024-01-15T10:30:00Z",
      "type": "text",
      "text": "Hello, world!",
      "local_path": null
    },
    {
      "id": 124,
      "date": "2024-01-15T14:00:00Z",
      "type": "photo",
      "text": "Check this out",
      "media": {
        "url": "https://cdn4.telegram-cdn.org/file/..."
      },
      "local_path": "media/photo_124.jpg"
    }
  ]
}
```

### Message types

| Type | Description | Media extensions |
|------|-------------|-----------------|
| `text` | Text-only message | - |
| `photo` | Message with photo | `.jpg` |
| `video` | Message with video | `.mp4` |
| `document` | Message with document | `.bin` |

### Directory layout

```
output/
  output.json          # Structured JSON archive
  media/               # Only created with --media flag
    photo_123.jpg
    video_456.mp4
    document_789.bin
```

## Development

```bash
# Build
make build

# Format code
make fmt

# Run linter (requires golangci-lint)
make lint

# Run go vet
make vet

# Clean build artifacts
make clean
```

## Project Structure

```
.
├── main.go                         # Entry point
├── cmd/
│   └── root.go                     # CLI flags, orchestration pipeline
├── internal/
│   ├── config/
│   │   └── config.go               # Config struct, validation, date parsing
│   ├── exporter/
│   │   ├── schema.go               # JSON output types
│   │   └── json.go                 # JSON file writer
│   └── scraper/
│       ├── scraper.go              # Web scraper for t.me/s/ pages
│       └── download.go             # Concurrent media downloader
├── scripts/
│   └── run_example.sh              # Example invocation
├── Makefile
├── .golangci.yml
├── go.mod
└── go.sum
```

## How It Works

1. **Scrape** — Fetches pages from `https://t.me/s/<channel>`, paginating backwards with `?before=<id>` until the start date is reached
2. **Parse** — Extracts message IDs, timestamps, text, and media URLs from the HTML
3. **Filter** — Keeps only messages within the `--from` / `--to` date range
4. **Download** *(optional)* — Downloads media files concurrently using a worker pool
5. **Export** — Writes the structured JSON archive to disk

## Limitations

- Only works with **public** channels (channels that have a `t.me/s/` web preview)
- Media URLs are extracted from the web preview and may not include full-resolution originals
- Rate-limited by a 200ms delay between page fetches to be polite to Telegram's servers

## License

MIT
