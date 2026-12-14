# gytdlp

**简体中文** | [English](README_en.md)

gytdlp 是用 Go 和 Fyne 开发的跨平台 yt-dlp 图形前端。可以批量下载 YouTube 视频、播放列表或 MP3，也可以用 Spotify 链接查找 YouTube 上的对应歌曲。

## 下载与安装

从 [最新版本](https://github.com/hyperlau/gytdlp/releases/latest) 下载并解压适合系统的文件。发行页提供 `SHA256SUMS.txt`。程序已嵌入中英文语言包和图标，无需安装 Go。

| 平台 | 发行包 | 启动方式 |
| --- | --- | --- |
| Windows x86_64 | `gytdlp-windows-x86_64.zip` | 双击 `gytdlp.exe` |
| macOS 13+ · Intel / Apple Silicon | `gytdlp-macos-universal.zip` | 打开 `gytdlp.app` |
| Linux x86_64 | `gytdlp-linux-x86_64.tar.gz` | 在解压目录运行 `./gytdlp` |

macOS 应用采用临时签名，未经 Apple 公证，首次启动时系统可能要求在“隐私与安全性”中确认。Linux 版基于 Ubuntu 22.04 构建，需要桌面环境和 OpenGL/X11 库。

## 快速开始

1. 每行粘贴一个完整链接。YouTube 和 Spotify 链接可以混排，空行会自动跳过。
2. 选择保存目录和格式。可以自动选择最佳格式、指定 MP4 或 MKV，或选择仅下载音频并转换为 MP3。
3. 下载公开视频时，建议先选择不使用 Cookie。目前在 Windows 沙盒测试中，尚未遇到因未导入 Cookie 而导致的下载失败。如果视频需要登录才能观看，可从浏览器导入 Cookie，或选择 Netscape 格式的 Cookie 文件。
4. 点击下载。遇到 YouTube 播放列表时，可为本批次选择整个列表或单个视频。Spotify 列表会自动展开。

### 进度与日志

独立窗口显示当前链接、单项进度和总进度。关闭窗口后任务仍会继续，点击“查看下载进度”即可重新打开。展开详情可查看 yt-dlp 日志。某项失败后队列会继续，失败链接汇总在日志末尾。

界面支持简体中文和英文。右下角按钮可在跟随系统、明亮和黑暗模式之间切换。调试控制台默认关闭。

## Spotify 单曲与公开播放列表

支持 `https://open.spotify.com/track/…` 和 `https://open.spotify.com/playlist/…`，包括分享参数和 `intl-xx` 路径。

程序读取歌名、歌手和时长，用 yt-dlp 搜索最多 5 个 YouTube 候选，过滤未指定的现场、翻唱和混音版本。下载来源是 YouTube，文件名采用“歌手 - 歌名”。匹配结果可能与原发行版本不同。程序不会下载 Spotify 音频或预览，也不会添加封面、歌词或 ID3 标签。

- **公开页面**无需登录。读到 100 首时，程序会询问是否继续下载已读取的歌曲，因为列表可能不完整。本地歌曲和播客等条目会跳过。
- **可选 API 模式**可在 Spotify 设置中输入 OAuth 访问令牌，或设置 `SPOTIFY_ACCESS_TOKEN`。程序仅在当前会话中使用令牌。对于自己拥有或参与协作的列表，可使用带 `playlist-read-private` 权限的令牌分页读取。任一页失败会跳过整个列表。详见 [Spotify API](https://developer.spotify.com/documentation/web-api/reference/get-playlists-items)。

## 工具与配置

首次下载时，程序在后台检查并补齐依赖。也可点击“下载/更新工具”手动更新。

- [yt-dlp](https://github.com/yt-dlp/yt-dlp) 负责搜索和下载。[Deno](https://deno.com/) 用于执行 JavaScript，低于 2.3.0 或无法运行时会重新下载。
- FFmpeg 和 ffprobe 负责媒体探测、合并与转换。优先使用工具目录中的完整组合，或使用 PATH 中位于同一目录的两个工具。自动下载使用 [b6.1.2-rc.1 静态构建](https://github.com/descriptinc/ffmpeg-ffprobe-static/releases/tag/b6.1.2-rc.1)。

| 平台 | 工具与配置目录 | 配置文件 |
| --- | --- | --- |
| Windows / Linux | 程序所在目录（需可写） | `gytdlp-config.json` |
| macOS | `~/Library/Application Support/gytdlp/` | `config.json` |

配置文件保存下载目录、格式、Cookie 选项与文件路径、语言、主题和调试控制台开关。

## 常见问题

- **首次下载等待较久**。查看工具下载状态，检查 GitHub 连接、剩余空间和目录写入权限。
- **下载失败或格式缺失**。展开详情查看错误，更新工具并确认链接可访问。若浏览器 Cookie 导入失败，关闭浏览器后重试或使用 Cookie 文件。

## 从源码构建

安装 Go 1.25+、C 编译器和 [Fyne](https://fyne.io/) 所需的平台开发库。Windows 构建脚本还需要 `windres`。

```sh
git clone https://github.com/hyperlau/gytdlp.git
cd gytdlp
go mod download
```

- Windows PowerShell：`./build.ps1`
- macOS / Linux：`go build -o gytdlp .`

[GitHub Actions](.github/workflows/release.yml) 在推送到 main 或手动触发时构建三个平台的发行包。推送 `vX.Y.Z` 标签后，所有平台构建成功才会发布。

## 版本记录

- [v1.1.1](https://github.com/hyperlau/gytdlp/releases/tag/v1.1.1) 默认不使用 Cookie，保留已有的有效设置。
- [v1.1.0](https://github.com/hyperlau/gytdlp/releases/tag/v1.1.0) 增加 FFmpeg 和 ffprobe 自动安装、主题切换，迁移到 Deno，改进下载日志和 Windows 中文输出。
- [v1.0.0](https://github.com/hyperlau/gytdlp/releases/tag/v1.0.0) 首次在 GitHub 发布 Windows、macOS 和 Linux 发行包。

## 贡献与许可

欢迎提交 Issue 和 Pull Request。反馈问题时请附上系统、版本和复现步骤，分享日志前请移除私人链接、Cookie、令牌和个人路径。

项目采用 [GPLv3](LICENSE)。请仅下载有权使用的内容，并遵守相关平台的服务条款。
