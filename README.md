# Discogs Metadata Plugin for Navidrome

[![Build](https://github.com/steji/navidrome-discogs-plugin/actions/workflows/build.yml/badge.svg)](https://github.com/steji/navidrome-discogs-plugin/actions/workflows/build.yml)
[![Latest](https://img.shields.io/github/v/release/steji/navidrome-discogs-plugin)](https://github.com/steji/navidrome-discogs-plugin/releases/latest/download/discogs.ndp)

**Attention: This plugin requires Navidrome 0.61.0 or later (built against the v0.64.2 plugin SDK).**

This plugin fetches album cover art and artist images from the [Discogs](https://www.discogs.com/) database search API. Works out of the box without authentication, with optional Personal Access Token support for higher Discogs API rate limits.

## Features

- Fetches album cover art via Discogs release search (`release_title` + `artist`)
- Fetches artist images via Discogs artist search
- Filters out common non-cover / placeholder image URLs (e.g. `spacer.gif`, `vinyl`, `disc`, `record`, `label`, `center`, `matrix`, `runout`, `back`)
- Falls back from `cover_image` to `thumb` when no suitable full cover image is present
- Optional Discogs Personal Access Token support for higher rate limits
- Returns `agent(retry_later)` on HTTP `429` responses so Navidrome handles backoff cleanly

## Installation

1. Download the `discogs.ndp` file from the [releases page](https://github.com/steji/navidrome-discogs-plugin/releases)
2. Copy it to your Navidrome plugins folder. Default location: `<navidrome-data-directory>/plugins/`
3. Add `discogs` to the `Agents` [configuration option](https://www.navidrome.org/docs/usage/configuration/options/#advanced-configuration). For example:
   ```toml
   # navidrome.toml
   Agents = "discogs,coverartarchive,deezer,lastfm"
   ```
   Or using an environment variable:
   ```
   ND_AGENTS=discogs,coverartarchive,deezer,lastfm
   ```
   The order determines priority — agents are tried in the specified order until one succeeds.
4. Open Navidrome and go to **Settings > Plugins > Discogs Metadata Agent**
5. Optionally configure your Discogs Personal Access Token (see [Configuration](#configuration) below)
6. Toggle the plugin to **Enabled**

## Configuration

Access the plugin configuration in Navidrome: **Settings > Plugins > Discogs Metadata Agent**

| Key | Required | Description |
|---|---|---|
| `token` | No | Optional [Discogs Personal Access Token](https://www.discogs.com/settings/developers) sent as `Authorization: Discogs token=<token>` for higher API rate limits. |

## How It Works

### Plugin Capabilities

| Capability | Purpose |
|---|---|
| **GetAlbumImages** | Queries Discogs `type=release` search using `release_title` and `artist` to return album cover art |
| **GetArtistImages** | Queries Discogs `type=artist` search using artist name to return artist images |

### Host Services

| Service | Usage |
|---|---|
| **HTTP** | Outbound GET requests to `api.discogs.com/database/search` |
| **Config** | Reads optional `token` setting for Discogs API authentication |

### Data Source

| Source | Endpoint | Data |
|---|---|---|
| Discogs Database Search API | `https://api.discogs.com/database/search` | Release cover art and artist imagery |

### Files

| File | Description |
|---|---|
| [main.go](main.go) | Plugin implementation (`GetAlbumImages`, `GetArtistImages`) |
| [main_test.go](main_test.go) | Unit tests using Navidrome PDK host mocks |
| [manifest.json](manifest.json) | Plugin metadata, permissions, and configuration schema |
| [Makefile](Makefile) | Build and packaging automation |

## Building

### Prerequisites
- **Recommended**: [TinyGo](https://tinygo.org/getting-started/install/) (produces smaller binary size)
- **Alternative**: Standard Go 1.25+ (larger binary but easier setup)
- `zip`

### Quick Build (Using Makefile)
```sh
# Run tests
make test

# Build plugin.wasm
make build

# Create distributable plugin package (discogs.ndp)
make package
```

### Manual Build Options

#### Using TinyGo (Recommended)
```sh
tinygo build -opt=2 -scheduler=none -no-debug -o plugin.wasm -target wasip1 -buildmode=c-shared .
zip -j discogs.ndp plugin.wasm manifest.json
```

#### Using Standard Go
```sh
GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm .
zip -j discogs.ndp plugin.wasm manifest.json
```

### Output
- `plugin.wasm`: The compiled WebAssembly module
- `discogs.ndp`: The complete plugin package ready for installation

## License

MIT — see [LICENSE](LICENSE).
