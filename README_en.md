# yt-dlp GUI Frontend

## GitHub release builds

[GitHub Actions](https://github.com/hyperlau/gytdlp/actions/workflows/release.yml) builds on main pushes and manual dispatch. A `vX.Y.Z` tag publishes a [GitHub Release](https://github.com/hyperlau/gytdlp/releases) only after all platform builds pass, including SHA256 checksums.

- Windows x86_64: ZIP with the GUI executable.
- macOS Universal: ZIP with a dual-architecture Intel/Apple Silicon `gytdlp.app`, requiring macOS 13+. Deno is selected for the running architecture.
- Linux x86_64: tar.gz built on Ubuntu 22.04; a desktop environment and system OpenGL/X11 libraries are required.

The macOS app is ad-hoc signed, without an Apple Developer certificate or notarization, so macOS may require approval in Privacy & Security on first launch. Packages embed translations and icons, exclude local configuration/logs/cookies, and download yt-dlp/Deno on first use. Missing FFmpeg/ffprobe tools are downloaded automatically for conversion and merging.

FFmpeg/ffprobe are reused from the tools directory, or from PATH when both are available in the same directory. Otherwise they are downloaded in the background; Download/Update Tools updates them too. Static binaries are pinned to [descriptinc/ffmpeg-ffprobe-static b6.1.2-rc.1](https://github.com/descriptinc/ffmpeg-ffprobe-static/releases/tag/b6.1.2-rc.1), supporting Windows x86_64, macOS Intel/Apple Silicon and Linux x86_64.

## Spotify tracks and public playlists

Paste `https://open.spotify.com/track/...` or `https://open.spotify.com/playlist/...`, including share parameters or internationalized paths. Mix Spotify and YouTube links on separate lines. Spotify lists expand into songs; the YouTube playlist confirmation applies only to YouTube links.

The app reads song names, artists and durations, searches five YouTube candidates with the existing yt-dlp executable, and compares metadata before downloading in the selected format. Unrequested live, cover and remix versions are rejected. Missing matches fail individually and the queue continues. Filenames use artist and song title. Overall progress counts the expanded download tasks. Spotify media and previews are not downloaded; spotDL and Python are not required.

Public pages require no login but may return only the first 100 tracks. At 100 tracks the app asks before downloading a potentially incomplete list. Local tracks and non-song entries are skipped.

Optional Spotify settings accept a user OAuth Access Token, also configurable via `SPOTIFY_ACCESS_TOKEN`. Tokens stay in memory for the session and are never written to configuration or logs. API pagination requires `playlist-read-private` scope and access to a playlist owned by the authorized user or one they collaborate on; arbitrary public playlists cannot be guaranteed through the current API. Any failed page rejects the whole list. Renew expired tokens yourself, or clear the token to use public pages. See [Spotify API documentation](https://developer.spotify.com/documentation/web-api/reference/get-playlists-items).

Matches cannot guarantee identical audio or release versions. Cover art, lyrics and ID3 tagging are not included. MP3 conversion uses automatically prepared FFmpeg/ffprobe.

**[简体中文](README.md)** | **English**

A yt-dlp GUI frontend application based on Go and Fyne for downloading YouTube videos. Supports automatic tool dependency detection, cookie import, and cross-platform operation.

## Features

- **Multi-language Support**: Supports Simplified Chinese and English, automatically selects based on system language on first run
- **Clean Graphical User Interface**: Based on Fyne framework, supports Windows, macOS, Linux
- **Smart Tool Management**: Automatically detects and downloads yt-dlp, Deno (JavaScript runtime), FFmpeg and ffprobe
- **Cookie Import Support**:
  - Automatic import from browsers (Chrome, Edge, Firefox, Brave, etc.)
  - Manual import of cookie files
  - No cookie option
- **Multiple Download Formats**:
  - Automatically select best format (default)
  - Download as MP4 format
  - Download as MKV format
  - Download audio only (MP3)
- **Playlist Support**: Automatically detects playlist links, option to download entire playlist
- **Real-time Download Log**: Shows detailed download progress, automatically scrolls to bottom
- **Configuration File Management**: Saves user settings (download path, format options, cookie settings, language preference)
- **Cross-platform Tool Paths**:
  - Windows/Linux: Tools downloaded to program directory
  - macOS: Tools downloaded to `~/Library/Application Support/gytdlp/`
- **Download Progress Display**: Shows download speed and completion percentage
- **Post-download Actions**: Option to open download folder

## System Requirements

### Basic Requirements
1. **Operating System**: Windows 7/10/11, macOS 10.13+, Linux (with GUI support)
2. **Runtime Environment**: No Go installation required, use pre-compiled executable directly

### Tool Dependencies (automatically downloaded by the program)
- **yt-dlp**: Video download engine
  - Windows: yt-dlp.exe
  - macOS: yt-dlp_macos
  - Linux: yt-dlp_linux
- **deno**: JavaScript runtime (improves YouTube video extraction)
  - Uses yt-dlp's recommended Deno 2.3.0 or newer. Missing, broken or outdated installations are downloaded again; `--js-runtimes deno:absolute-path` explicitly selects the managed runtime. See the [official EJS guide](https://github.com/yt-dlp/yt-dlp/wiki/EJS).
  - Windows: deno.exe (automatically extracted from ZIP file)
  - macOS: deno (automatically extracted from ZIP file)
  - Linux: deno (automatically extracted from ZIP file)

### Compilation Requirements (for building from source only)
- Go 1.25 or higher
- Fyne GUI framework dependencies

## Quick Start

Paste one complete video or playlist URL per line. Blank lines are ignored and URLs are downloaded in order. Failed downloads do not prevent later URLs from being attempted. The playlist choice applies to all playlist links in the batch.

### Method 1: Using Pre-compiled Version (Recommended)
1. Download the appropriate compressed package for your platform from [Releases](https://github.com/hyperlau/gytdlp/releases)
2. Extract to any directory
3. Run `gytdlp.exe` (Windows) or `./gytdlp` (macOS/Linux)

English and Chinese translations are embedded in the executable. No external `i18n` folder is needed to run the app. You can distribute just the main executable; yt-dlp, Deno, FFmpeg and ffprobe are checked and downloaded automatically when needed.

### Method 2: Building from Source
```bash
# 1. Clone the project
git clone https://github.com/yourusername/gytdlp.git
cd gytdlp

# 2. Install dependencies
go mod tidy

# 3. Build the application
./build.ps1  # Windows: embedded icon, hidden console by default (requires windres)
# or
go build -o gytdlp      # macOS/Linux
```

### Method 3: Using Development Script (Windows)
Double-click the `run.bat` file in the project directory, the program will automatically build and run.

## Usage

### First Run
1. After starting the program, it will automatically check for required tools (yt-dlp and deno)
2. If tools are missing, the program will prompt and automatically download the latest versions
3. After download completes, you can use the program normally

### Main Interface Description
```
+-----------------------------------------------+
|        yt-dlp GUI Frontend                    |
+-----------------------------------------------+
| YouTube Video URL:                            |
| [_________________________________________]   |
|                                                |
| Download Path:                                 |
| [C:\Users\...\Downloads]          [Browse...]  |
|                                                |
| Download Format: [Auto Select Best Format▼]    |
|                                                |
| Cookie Import: [Auto Import from Browser▼]     |
| Cookie File: [_________________] [Browse...]   |
|                                                |
|      [Download Video] [Clear Log] [Download/Update Tools] |
|                                                |
| Download Log:                                  |
| +-------------------------------------------+ |
| | yt-dlp GUI Frontend                        | |
| | Version 1.0                                | |
| | Ready - Please enter YouTube URL           | |
| |                                           | |
| +-------------------------------------------+ |
|                                                |
| Hint: Tools automatically checked on download | |
| Formats: MP4/MKV/Audio | Cookie import (auto/manual)|
+-----------------------------------------------+
```

### Download Steps
1. **Paste URL**: Paste YouTube video or playlist URL in the "YouTube Video URL" input box
2. **Select Download Path** (optional):
   - Use default download path (system Downloads folder)
   - Click "Browse..." button to select other folder
3. **Select Download Format** (optional):
   - Auto select best format: yt-dlp automatically selects best quality
   - Download as MP4 format: Convert to MP4 container format
   - Download as MKV format: Convert to MKV container format
   - Download audio only: Extract audio and convert to MP3 format
4. **Configure Cookie Import** (optional):
   - "No Cookies": Don't import any cookies
   - "Auto Import from Browser": Program automatically detects installed browsers and imports cookies
   - "Manual Import Cookie File": Manually select cookie file (Netscape format)
5. **Start Download**: Click "Download Video" button
6. **Playlist Handling**: If link contains playlist, program will ask whether to download entire playlist
7. **View Progress**: View real-time download progress in log area
8. **Completion Action**: After download completes, confirmation dialog will ask whether to open download folder

### Cookie Import Function
Cookie import can help download videos that require login or age verification:
- **Auto Import**: Program detects browsers installed in system (Chrome, Edge, Firefox, Brave, etc.) and automatically imports cookies
- **Manual Import**: Supports importing Netscape format cookie files (can be exported from browser extensions)
- **No Cookies**: For public videos, cookies can be omitted

## Project Structure

```
gytdlp/
├── main.go              # Main program file (GUI version)
├── config.go            # Configuration file management
├── browserdetect.go     # Browser detection and cookie import
├── go.mod               # Go module definition
├── go.sum               # Dependency checksum
├── README.md            # Project documentation (Chinese)
├── README_en.md         # Project documentation (English)
└── run.bat              # Windows startup script (optional)
```

### Tool File Locations
- **Windows/Linux**: Tool files (yt-dlp, deno) located in program directory
- **macOS**: Tool files located in `~/Library/Application Support/gytdlp/` directory

### Configuration File Locations
- **Windows/Linux**: `program directory/gytdlp-config.json`
- **macOS**: `~/Library/Application Support/gytdlp/config.json`

Configuration file stores the following settings:
- Download path
- Download format option
- Cookie import option
- Cookie file path

## Technology Stack

- **Go 1.25+**: Backend programming language
- **Fyne v2.7.3**: Cross-platform GUI framework
- **yt-dlp**: Video download engine (via command line invocation)
- **deno**: JavaScript runtime (improves YouTube video extraction)
- **archiver/v3**: ZIP file extraction support

## Frequently Asked Questions

### 1. Program Won't Start
- **Windows**: Ensure system has necessary runtime libraries installed (like Visual C++ Redistributable)
- **macOS**: First run may require right-click and select "Open" to bypass Gatekeeper
- **Linux**: Ensure GUI environment and necessary dependency libraries are installed

### 2. Download Fails or Incomplete Format
- Check if network connection is normal
- Ensure YouTube URL is correct and video is accessible
- Some videos may require login or age verification, try using cookie import function
- Ensure deno tool exists to support complete JavaScript extraction functionality

### 3. Cookie Import Issues
- **Auto Import Fails**: Ensure browser is installed and not running
- **Manual Import Fails**: Ensure cookie file format is correct (Netscape format)
- **Permission Issues**: On some systems may require administrator privileges to access browser cookie storage

### 4. Tool Auto-download Issues
- **Download Fails**: Check network connection, ensure GitHub is accessible
- **ZIP Extraction Fails**: Ensure sufficient disk space and file permissions
- **macOS Tool Path**: Program automatically creates `~/Library/Application Support/gytdlp/` directory
- **Manual Tool Download**: Can click "Download/Update Tools" button on interface
- **Tool Version Updates**: Program downloads latest versions of yt-dlp and deno

### 5. Interface Display Abnormalities
- Ensure system supports Fyne GUI
- Update graphics card drivers
- Try adjusting system display scaling settings

## Advanced Usage

### Custom Download Options
If more download options are needed, can directly use yt-dlp:

```bash
# Windows
yt-dlp.exe [options] [video URL]

# macOS/Linux
./yt-dlp_macos [options] [video URL]
```

Common options:
- `-f best`: Download best quality
- `--format mp4`: Specify format
- `-o "%(title)s.%(ext)s"`: Custom filename
- `--cookies-from-browser chrome`: Import cookies from Chrome

### Modifying from Source Code
If need to modify interface or functionality:
1. Edit `main.go`, `config.go`, or `browserdetect.go` files
2. Rebuild: `go build -o gytdlp.exe`
3. Test run

### Cross-platform Building
```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o gytdlp-windows.exe

# macOS
GOOS=darwin GOARCH=amd64 go build -o gytdlp-macos

# Linux
GOOS=linux GOARCH=amd64 go build -o gytdlp-linux
```

## Development Notes

### Dependency Management
```bash
# Update Fyne dependencies
go get fyne.io/fyne/v2@latest

# Update archiver dependencies
go get github.com/mholt/archiver/v3@latest

# Clean and re-download dependencies
go mod tidy
```

### Development Environment Setup
1. Install Go 1.25 or higher
2. Install Fyne development tools: `go install fyne.io/fyne/v2/cmd/fyne@latest`
3. Clone project and install dependencies

## License

This project is open source under GNU General Public License v3.0 (GPLv3). See [LICENSE](LICENSE) file for details.

### GPLv3 Main Terms
- **Free Use**: Can freely use, study, modify and distribute this software
- **Open Source Requirement**: Any derivative works based on this software must be open source under same GPLv3 license
- **Copyright Notice**: Must retain original copyright notice and license text
- **Disclaimer**: This software is provided "as is", without any express or implied warranty

### Why Choose GPLv3?
GPLv3 ensures software and its derivative works always remain free and open source, protecting users' rights to freely use, modify and distribute software, while preventing free software from being made proprietary.

## Contributing

Welcome to submit Issues and Pull Requests to improve the project:

1. Fork the project
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add some amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open Pull Request

## Disclaimer

This tool is for personal learning and research purposes only. Please comply with YouTube's terms of service and copyright laws. Users are responsible for any legal risks that may arise from using this tool.

## Changelog

### v6.0.0 (2026-03-12)
- **Added Multi-language Support**:
  - Supports Simplified Chinese and English interfaces
  - Automatically selects based on system language on first run
  - Can manually switch language in settings
  - Language preference saved to configuration file
- **Added Language Management System** (`i18n.go`):
  - System language auto-detection
  - JSON format language pack support
  - Dynamic language switching
- **Updated User Interface**:
  - Added language selector
  - All interface text localized
  - Improved layout to accommodate new controls

### v5.0.0 (2026-03-12)
- **Added Cookie Import Function**:
  - Auto import from browser (supports Chrome, Edge, Firefox, Brave, etc.)
  - Manual import of cookie files (Netscape format)
  - No cookie option
- **Added Configuration File Management**:
  - Saves download path, format options, cookie settings
  - Cross-platform configuration file location management
- **Added Browser Detection Module** (`browserdetect.go`):
  - Automatically detects browsers installed in system
  - Supports Windows, macOS, Linux platforms
- **Improved Tool Download Progress Display**:
  - Shows download speed and completion percentage
  - Better error handling and user feedback
- **Optimized User Interface**:
  - Added cookie-related controls
  - Improved bottom hint information
  - Better state management

### v4.0.0 (2026-03-11)
- Added external tool dependency detection and auto-download function
- Improved bun download: handles ZIP files, auto-extracts and cleans up
- Added `github.com/mholt/archiver/v3` dependency for ZIP extraction support
- Modified tool download paths:
  - Windows/Linux: Tools downloaded to program directory
  - macOS: Tools downloaded to `~/Library/Application Support/gytdlp/`
- Changed all cross-platform variables to global variables, unified platform configuration management
- Fixed cross-platform yt-dlp filenames (macOS: yt-dlp_macos, Linux: yt-dlp_linux)
- Added "Download/Update Tools" button, supports manual tool updates

### v3.0.0 (2026-03-11)
- Added multiple download format options: MP4, MKV, audio-only
- Added download path selection and browse function
- Added playlist detection and confirmation download
- Improved log auto-scroll to bottom function
- Integrated bun.exe as JavaScript runtime support
- Option to open folder after download completes
- Optimized user interface and user experience

### v2.0.0 (2026-03-10)
- Added Fyne GUI interface
- Real-time log display
- Download status feedback
- Clear log function

### v1.0.0 (2026-03-10)
- Initial console version released
- Basic interactive interface
- Integrated yt-dlp download function

## Acknowledgments

- [yt-dlp](https://github.com/yt-dlp/yt-dlp): Powerful video download tool
- [Fyne](https://fyne.io/): Excellent Go language GUI framework
- [Deno](https://deno.com/): JavaScript runtime
- [archiver](https://github.com/mholt/archiver): Go language compression/decompression library

---

**Note**: This project is an open source learning project, please use reasonably and respect copyright.
