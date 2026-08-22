# Lofi-CLI

A personal fork of [cliamp](https://github.com/bjarneo/cliamp) — a retro terminal music player inspired by Winamp — reconfigured to boot straight into curated local "mood station" playlists instead of internet radio. Everything cliamp does is still here: local files, streams, podcasts, YouTube, YouTube Music, SoundCloud, Bilibili, Spotify, NetEase Cloud Music, Xiaoyuzhou (小宇宙), Navidrome, Plex, Jellyfin, and Audiobookshelf, with a spectrum visualizer, parametric EQ, and playlist management. It's just not the default anymore.

Built with [Bubbletea](https://github.com/charmbracelet/bubbletea), [Lip Gloss](https://github.com/charmbracelet/lipgloss), [Beep](https://github.com/gopxl/beep), and [go-librespot](https://github.com/devgianlu/go-librespot).

## Install

This fork isn't published anywhere (no Homebrew/AUR/Nix/Go-module package) — build it from source:

**Prerequisites:**

- [Go](https://go.dev/dl/) 1.26 or later
- ALSA development headers (Linux only — required by the audio backend)
- **macOS:** `brew install flac libvorbis libogg mpg123 pkg-config`
- **Linux (Debian/Ubuntu):** `sudo apt install libasound2-dev libflac-dev libvorbis-dev libogg-dev libmpg123-dev`
- **Linux (Fedora):** `sudo dnf install alsa-lib-devel flac-devel libvorbis-devel libogg-devel mpg123-devel`
- **Linux (Arch):** `sudo pacman -S alsa-lib flac libvorbis libogg mpg123`

**Clone and build:**

```sh
git clone https://github.com/nickybmon/Lofi-CLI.git
cd Lofi-CLI
make && make install
```

`make install` puts the `lofi-cli` binary in `~/.local/bin/` — make sure that's on your `PATH` so you can launch it from anywhere. Without Make: `go build -o lofi-cli .`

**Optional runtime dependencies:**

- [ffmpeg](https://ffmpeg.org/) — for AAC, ALAC, Opus, and WMA playback
- [yt-dlp](https://github.com/yt-dlp/yt-dlp) — for YouTube, YouTube Music, SoundCloud, Bandcamp, Bilibili, and NetEase Cloud Music

On macOS: `brew install ffmpeg yt-dlp`. On Linux, use your distribution's package manager.

## Quick Start

```sh
lofi-cli                           # boot into your default mood station
lofi-cli ~/Music                   # play a directory
lofi-cli *.mp3 *.flac              # play files
lofi-cli https://example.com/stream  # play a URL
```

Press `Ctrl+K` to see all keybindings.

**Configure remote providers** (Navidrome, Plex, Jellyfin, Audiobookshelf, Spotify, YouTube Music, NetEase Cloud Music) with the interactive wizard:

```sh
lofi-cli setup
```

It walks you through each provider, validates the connection, and writes the right block to your config file (`~/.config/cliamp/config.toml` — the config directory name is unchanged from upstream cliamp). See [docs/cli.md](docs/cli.md#setup-wizard) for details.

## Mood Stations

The default experience here is different from upstream cliamp: instead of opening to internet radio, this fork boots straight into a local playlist folder ("station") that loops and shuffles automatically.

**How it's set up:**

- Each station is a folder of audio files under `~/Music/lofi-stations/<station-name>/`.
- Each station has a matching playlist file at `~/.config/cliamp/playlists/NN-<station-name>.toml` (the numeric prefix controls cycling order):
  ```toml
  [[dir]]
  path = "~/Music/lofi-stations/<station-name>"
  recursive = false
  ```
- `~/.config/cliamp/config.toml` sets `provider = "local"`, `playlist = "01-<first-station>"`, `repeat = "all"`, `shuffle = true`, and `auto_play = true` so the app starts playing immediately with no keypress.

**While running:**

- `{` / `}` — jump to the previous/next station, from anywhere in the app.
- `L` — browse all local playlists (stations) directly.

To add a new station, create the folder and playlist file following the pattern above — no code changes needed.

## Radio

Press `R` in the player to browse and search 30,000+ online radio stations from the [Radio Browser](https://www.radio-browser.info/) directory.

Add your own stations to `~/.config/cliamp/radios.toml`. See [docs/configuration.md](docs/configuration.md#custom-radio-stations).

## Docs

Full documentation lives in [`docs/`](docs/) in this repo — see [docs/keybindings.md](docs/keybindings.md), [docs/cli.md](docs/cli.md), and [docs/configuration.md](docs/configuration.md) to start. (Upstream cliamp's hosted docs at [cliamp.stream](https://cliamp.stream) describe the original project, not this fork's local-first defaults.)

## Troubleshooting

**No audio output (silence with no errors)**

On Linux systems using PipeWire or PulseAudio, the ALSA backend needs a bridge package to route audio through your sound server:

- **PipeWire:** `pipewire-alsa`
- **PulseAudio:** `pulseaudio-alsa`

Install the appropriate package for your system:

```sh
# PipeWire (Arch)
sudo pacman -S pipewire-alsa

# PulseAudio (Arch)
sudo pacman -S pulseaudio-alsa

# Debian/Ubuntu (PipeWire)
sudo apt install pipewire-alsa
```

## Credits

This is a personal fork maintained by [nickybmon](https://github.com/nickybmon). All credit for the original player goes to [bjarneo](https://x.com/iamdothash) — see [bjarneo/cliamp](https://github.com/bjarneo/cliamp).

## Disclaimer

Use this software at your own risk. We are not responsible for any damages or issues that may arise from using this software.
