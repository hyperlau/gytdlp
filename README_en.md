# gytdlp

[简体中文](README.md) | **English**

gytdlp is a cross-platform desktop app for yt-dlp built with Go and Fyne. Download YouTube videos, playlists or MP3s in batches, or use Spotify links to find matching songs on YouTube.

## Download and installation

Download and extract the archive for your system from the [latest release](https://github.com/hyperlau/gytdlp/releases/latest). The release includes `SHA256SUMS.txt`. Both translations and the icon are embedded. Go is only needed to build from source.

| Platform | Archive | How to start |
| --- | --- | --- |
| Windows x86_64 | `gytdlp-windows-x86_64.zip` | Double-click `gytdlp.exe` |
| macOS 13+ · Intel / Apple Silicon | `gytdlp-macos-universal.zip` | Open `gytdlp.app` |
| Linux x86_64 | `gytdlp-linux-x86_64.tar.gz` | Run `./gytdlp` in the extracted directory |

The macOS app is ad-hoc signed and has no Apple notarization. macOS may ask for approval in Privacy & Security on first launch. The Linux build targets Ubuntu 22.04 and requires a desktop environment with OpenGL/X11 libraries.

## Quick start

1. Paste one complete URL per line. You can mix YouTube and Spotify links. Blank lines are skipped.
2. Choose a folder and format. Use automatic quality selection, choose MP4 or MKV, or select audio only to convert to MP3.
3. For public videos, try downloading without cookies first. In Windows Sandbox tests so far, no downloads have failed because cookies were missing. If a video requires sign-in, import cookies from a browser or select a Netscape-format cookie file.
4. Start the download. For YouTube playlists, choose the full playlist or a single video for the batch. Spotify playlists expand automatically.

### Progress and logs

The progress window shows the current URL, its progress and overall progress. Closing it keeps the queue running. Select **Show download progress** to reopen it. Expand the details to see yt-dlp output. The queue continues after errors and lists failed URLs at the end of the log.

The interface supports Simplified Chinese and English. The bottom-right button cycles through system, light and dark themes. The debug console is off by default.

## Spotify tracks and public playlists

Use `https://open.spotify.com/track/…` or `https://open.spotify.com/playlist/…`. Share parameters and `intl-xx` paths are supported.

The app compares title, artist and duration against up to five YouTube results from yt-dlp and filters out unrequested live versions, covers and remixes. Downloads come from YouTube and use “Artist - Title” filenames. Matches may differ from the original release. The app skips Spotify audio and previews and does not add artwork, lyrics or ID3 tags.

- **Public pages** require no login. At 100 tracks, the app asks whether to continue with the available songs because the list may be incomplete. Local tracks and podcasts are skipped.
- **Optional API mode** accepts an OAuth access token in Spotify settings or via `SPOTIFY_ACCESS_TOKEN`. The app keeps it in memory for the session. For playlists you own or collaborate on, use a token with `playlist-read-private` for paginated access. If any page fails, the entire playlist is skipped. See the [Spotify API](https://developer.spotify.com/documentation/web-api/reference/get-playlists-items).

## Tools and settings

The app checks dependencies in the background on the first download and fetches missing tools. Select **Download/Update Tools** to update them manually.

- [yt-dlp](https://github.com/yt-dlp/yt-dlp) handles searches and downloads. [Deno](https://deno.com/) runs JavaScript. The app replaces broken installations and versions older than 2.3.0.
- FFmpeg and ffprobe inspect, merge and convert media. The app looks for both tools in its tools directory, then in a shared directory on PATH. Automatic downloads use the [b6.1.2-rc.1 static builds](https://github.com/descriptinc/ffmpeg-ffprobe-static/releases/tag/b6.1.2-rc.1).

| Platform | Tools and settings directory | Settings file |
| --- | --- | --- |
| Windows / Linux | Executable directory (must be writable) | `gytdlp-config.json` |
| macOS | `~/Library/Application Support/gytdlp/` | `config.json` |

Settings include the download folder, format, cookie mode and file path, language, theme and debug console preference.

## Troubleshooting

- **First download taking a while?** Check tool download status, GitHub connectivity, free space and directory permissions.
- **Download failed or formats missing?** Expand details, update the tools and check that the link is accessible. If cookie import fails, close the browser and retry or use a cookie file.

## Build from source

Install Go 1.25+, a C compiler and the platform development libraries required by [Fyne](https://fyne.io/). The Windows build script also requires `windres`.

```sh
git clone https://github.com/hyperlau/gytdlp.git
cd gytdlp
go mod download
```

- Windows PowerShell: `./build.ps1`
- macOS / Linux: `go build -o gytdlp .`

[GitHub Actions](.github/workflows/release.yml) builds all three packages on pushes to main or manual runs. A `vX.Y.Z` tag publishes a release once all builds succeed.

## Release history

- [v1.1.1](https://github.com/hyperlau/gytdlp/releases/tag/v1.1.1) disables cookies by default and preserves valid saved settings.
- [v1.1.0](https://github.com/hyperlau/gytdlp/releases/tag/v1.1.0) adds automatic FFmpeg and ffprobe setup, theme switching, Deno support, improved logs and a fix for Chinese console output on Windows.
- [v1.0.0](https://github.com/hyperlau/gytdlp/releases/tag/v1.0.0) was the first GitHub release for Windows, macOS and Linux.

## Contributions and license

Issues and pull requests are welcome. Include your OS, app version and steps to reproduce. Remove private URLs, cookies, tokens and personal paths before sharing logs.

This project uses [GPLv3](LICENSE). Only download content you have permission to use and follow the applicable platform terms.
