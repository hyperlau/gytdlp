# yt-dlp GUI 前端

**简体中文** | [English](README_en.md)

一个基于 Go 和 Fyne 的 yt-dlp GUI 前端应用程序，用于下载 YouTube 视频。支持自动工具依赖检测、Cookie 导入和跨平台运行。

## 功能特性

- **多语言支持**：支持简体中文和英文，首次运行时自动根据系统语言选择
- **简洁的图形用户界面**：基于 Fyne 框架，支持 Windows、macOS、Linux
- **智能工具管理**：自动检测并下载 yt-dlp、Deno（JavaScript 运行时）、FFmpeg 和 ffprobe
- **Cookie 导入支持**：
  - 自动从浏览器导入（Chrome、Edge、Firefox、Brave 等）
  - 手动导入 Cookie 文件
  - 不使用 Cookie 选项
- **多种下载格式**：
  - 自动选择最佳格式（默认）
  - 下载为 MP4 格式
  - 下载为 MKV 格式
  - 只下载音频（MP3）
- **播放列表支持**：自动检测播放列表链接，可选择下载整个播放列表
- **实时下载日志**：显示详细下载进度，自动滚动到底部
- **配置文件管理**：保存用户设置（下载路径、格式选项、Cookie 设置、语言偏好）
- **跨平台工具路径**：
  - Windows/Linux：工具下载到程序所在目录
  - macOS：工具下载到 `~/Library/Application Support/gytdlp/`
- **下载进度显示**：显示下载速度和完成百分比
- **下载完成后操作**：可选择打开下载文件夹

## 系统要求

### GitHub 发行包与自动构建

[GitHub Actions](https://github.com/hyperlau/gytdlp/actions/workflows/release.yml) 在推送 main 或手动运行时构建并上传三种发行包；推送 `vX.Y.Z` 标签时，全部平台构建通过后自动发布到 [Releases](https://github.com/hyperlau/gytdlp/releases)，并提供 SHA256 校验文件。

- Windows x86_64：ZIP，包含 GUI exe。
- macOS Universal：ZIP，包含 Intel x86_64 与 Apple Silicon arm64 双架构 `gytdlp.app`，最低 macOS 13；Deno 按运行架构自动下载。
- Linux x86_64：tar.gz，基于 Ubuntu 22.04 构建；运行需要桌面环境以及系统 OpenGL/X11 库。

macOS 包使用 ad-hoc 签名，未使用 Apple Developer 证书或 Apple 公证，首次启动可能需要在系统“隐私与安全性”中允许打开。发行包包含语言和图标资源，不打包本地配置、日志或 Cookie；yt-dlp/Deno 首次使用时下载，缺少 FFmpeg/ffprobe 时也会自动补齐，无需手动安装。

### 基本要求
1. **操作系统**：Windows 7/10/11、macOS 10.13+、Linux（支持 GUI）
2. **运行环境**：无需安装 Go，直接使用预编译的可执行文件

### 工具依赖（程序会自动下载）
- **FFmpeg / ffprobe**：用于 MP3 转换、音视频合并及媒体探测。优先复用工具目录或系统 PATH 中同目录的完整工具对，缺失时后台下载；手动“下载/更新工具”也会更新两者。支持 Windows x86_64、macOS Intel/Apple Silicon 和 Linux x86_64。静态二进制固定使用 [descriptinc/ffmpeg-ffprobe-static b6.1.2-rc.1](https://github.com/descriptinc/ffmpeg-ffprobe-static/releases/tag/b6.1.2-rc.1)。
- **yt-dlp**：视频下载引擎
  - Windows: yt-dlp.exe
  - macOS: yt-dlp_macos
  - Linux: yt-dlp_linux
- **deno**：JavaScript 运行时（改善 YouTube 视频提取）
  - 使用 yt-dlp 推荐的 Deno 2.3.0 或以上版本；旧版或损坏的 Deno 会自动重新下载，并通过 `--js-runtimes deno:绝对路径` 显式指定。参考 [yt-dlp EJS 官方说明](https://github.com/yt-dlp/yt-dlp/wiki/EJS)。
  - Windows: deno.exe（从 ZIP 文件自动解压）
  - macOS: deno（从 ZIP 文件自动解压）
  - Linux: deno（从 ZIP 文件自动解压）

### 编译要求（仅用于从源代码构建）
- Go 1.25 或更高版本
- Fyne GUI 框架依赖

## 快速开始

### Spotify 单曲和公开播放列表

输入框接受 `https://open.spotify.com/track/...` 和 `https://open.spotify.com/playlist/...`，支持分享链接的查询参数、`intl-xx` 路径，可与 YouTube 链接混合多行输入。Spotify 播放列表自动展开歌曲，YouTube 的“整个列表 / 单个视频”选择只影响 YouTube 链接。

程序读取 Spotify 的歌名、歌手和时长，通过现有 yt-dlp 搜索 5 个 YouTube 候选，比较标题、歌手、时长，并排除原曲未标注的现场、翻唱、混音等版本。找到合适候选后按所选格式下载 YouTube 内容；未找到匹配则记录失败并继续。文件名使用“歌手 - 歌名”，进度窗口的全局进度按展开后的下载项数量计算。Spotify 音频、预览音频和 DRM 内容不会被下载，也不需要安装 spotDL 或 Python。

默认无需 Spotify 登录。公开嵌入页面通常最多返回前 100 首；达到 100 首会先询问是否只下载已读取歌曲，避免将部分列表当成完整列表。本地歌曲、播客等条目会跳过。公开页面不可访问时会显示失败信息。

“Spotify 设置”可选填写用户 OAuth Access Token（也可使用环境变量 `SPOTIFY_ACCESS_TOKEN`），令牌仅在当前会话保存，不写入配置或日志。通过 API 读取列表需要 `playlist-read-private` 权限；Spotify 当前接口只允许读取授权用户拥有或参与协作的列表，因此令牌不能保证读取任意公开列表。API 模式会跟随分页获取全部条目，任一页失败会放弃该列表，不静默下载部分内容。令牌过期后需更新，清空即可恢复公开页面模式。参见 [Spotify 官方列表 API 文档](https://developer.spotify.com/documentation/web-api/reference/get-playlists-items)。

匹配基于搜索元数据，无法保证与 Spotify 音源或具体发行版本完全相同；本功能未包含封面、歌词和 ID3 标签写入。MP3 转换使用程序自动准备的 FFmpeg/ffprobe。

链接输入框支持多行，每行一个完整的视频或播放列表链接。空行自动跳过，链接按顺序下载；部分下载失败时仍会尝试后续链接。包含播放列表时，弹窗选择适用于本批次所有播放列表链接。

### 方法一：使用预编译版本（推荐）
1. 从 [Releases](https://github.com/hyperlau/gytdlp/releases) 页面下载对应平台的压缩包
2. 解压到任意目录
3. 运行 `gytdlp.exe`（Windows）或 `./gytdlp`（macOS/Linux）

中英文语言资源已嵌入可执行文件，运行时无需携带 `i18n` 文件夹。只需分发主程序即可启动；下载时所需的 yt-dlp、Deno、FFmpeg 和 ffprobe 由程序自动检查和下载。

### 方法二：从源代码构建
```bash
# 1. 克隆项目
git clone https://github.com/yourusername/gytdlp.git
cd gytdlp

# 2. 安装依赖
go mod tidy

# 3. 构建应用程序
./build.ps1  # Windows：内嵌图标，默认不显示控制台（需安装 windres）
# 或
go build -o gytdlp      # macOS/Linux
```

### 方法三：使用开发脚本（Windows）
双击项目目录中的 `run.bat` 文件，程序将自动构建并运行。

## 使用方法

### 首次运行
1. 启动程序后，程序会自动检查所需的工具（yt-dlp 和 deno）
2. 如果工具缺失，程序会提示并自动下载最新版本
3. 下载完成后即可正常使用

### 主界面说明
```
+-----------------------------------------------+
|        yt-dlp GUI 前端                        |
+-----------------------------------------------+
| YouTube 视频链接:                             |
| [_________________________________________]   |
|                                                |
| 下载路径:                                      |
| [C:\Users\...\Downloads]          [浏览...]   |
|                                                |
| 下载选项: [自动选择最佳格式▼]                  |
|                                                |
| Cookie 导入: [自动从浏览器导入▼]              |
| Cookie 文件: [_________________] [浏览...]    |
|                                                |
|      [下载视频]   [清空日志]   [下载/更新工具] |
|                                                |
| 下载日志:                                      |
| +-------------------------------------------+ |
| | yt-dlp GUI 前端                            | |
| | 版本 1.0                                  | |
| | 就绪 - 请输入 YouTube 链接                | |
| |                                           | |
| +-------------------------------------------+ |
|                                                |
| 提示: 工具在下载时自动检查 | 支持播放列表下载   |
| 格式: MP4/MKV/音频 | 支持 Cookie 导入(自动/手动)|
+-----------------------------------------------+
```

### 下载步骤
1. **粘贴链接**：在 "YouTube 视频链接" 输入框中粘贴 YouTube 视频或播放列表链接
2. **选择下载路径**（可选）：
   - 使用默认下载路径（系统 Downloads 文件夹）
   - 点击 "浏览..." 按钮选择其他文件夹
3. **选择下载格式**（可选）：
   - 自动选择最佳格式：yt-dlp 自动选择最佳质量
   - 下载为 MP4 格式：转换为 MP4 容器格式
   - 下载为 MKV 格式：转换为 MKV 容器格式
   - 只下载音频：提取音频并转换为 MP3 格式
4. **配置 Cookie 导入**（可选）：
   - "不使用 Cookie"：不导入任何 Cookie
   - "自动从浏览器导入"：程序自动检测已安装的浏览器并导入 Cookie
   - "手动导入 Cookie 文件"：手动选择 Cookie 文件（Netscape 格式）
5. **开始下载**：点击 "下载视频" 按钮
6. **播放列表处理**：如果链接包含播放列表，程序会询问是否下载整个播放列表
7. **查看进度**：在日志区域查看实时下载进度
8. **完成操作**：下载完成后，会弹出确认对话框询问是否打开下载文件夹

### Cookie 导入功能
Cookie 导入可以帮助下载需要登录或年龄验证的视频：
- **自动导入**：程序检测系统中已安装的浏览器（Chrome、Edge、Firefox、Brave 等）并自动导入 Cookie
- **手动导入**：支持导入 Netscape 格式的 Cookie 文件（可从浏览器扩展导出）
- **不使用 Cookie**：对于公开视频，可以不使用 Cookie

## 项目结构

```
gytdlp/
├── main.go              # 主程序文件（GUI 版本）
├── config.go            # 配置文件管理
├── browserdetect.go     # 浏览器检测和 Cookie 导入
├── go.mod               # Go 模块定义
├── go.sum               # 依赖校验
├── README.md            # 项目说明
└── run.bat              # Windows 启动脚本（可选）
```

### 工具文件位置
- **Windows/Linux**：工具文件（yt-dlp、deno）位于程序所在目录
- **macOS**：工具文件位于 `~/Library/Application Support/gytdlp/` 目录

### 配置文件位置
- **Windows/Linux**：`程序目录/gytdlp-config.json`
- **macOS**：`~/Library/Application Support/gytdlp/config.json`

配置文件存储以下设置：
- 下载路径
- 下载格式选项
- Cookie 导入选项
- Cookie 文件路径

## 技术栈

- **Go 1.25+**：后端编程语言
- **Fyne v2.7.3**：跨平台 GUI 框架
- **yt-dlp**：视频下载引擎（通过命令行调用）
- **deno**：JavaScript 运行时（改善 YouTube 视频提取）
- **archiver/v3**：ZIP 文件解压支持

## 常见问题

### 1. 程序无法启动
- **Windows**：确保系统已安装必要的运行库（如 Visual C++ Redistributable）
- **macOS**：首次运行可能需要右键点击并选择"打开"来绕过 Gatekeeper
- **Linux**：确保已安装 GUI 环境和必要的依赖库

### 2. 下载失败或格式不全
- 检查网络连接是否正常
- 确保 YouTube 链接正确且视频可访问
- 某些视频可能需要登录或年龄验证，尝试使用 Cookie 导入功能
- 确保 deno 工具存在以支持完整的 JavaScript 提取功能

### 3. Cookie 导入问题
- **自动导入失败**：确保浏览器已安装且未在运行状态
- **手动导入失败**：确保 Cookie 文件格式正确（Netscape 格式）
- **权限问题**：在某些系统上可能需要管理员权限访问浏览器 Cookie 存储

### 4. 工具自动下载问题
- **下载失败**：检查网络连接，确保可以访问 GitHub
- **ZIP 解压失败**：确保有足够的磁盘空间和文件权限
- **macOS 工具路径**：程序会自动创建 `~/Library/Application Support/gytdlp/` 目录
- **手动下载工具**：可以点击界面上的"下载/更新工具"按钮
- **工具版本更新**：程序会下载最新版本的 yt-dlp 和 deno

### 5. 界面显示异常
- 确保系统支持 Fyne GUI
- 更新显卡驱动程序
- 尝试调整系统显示缩放设置

## 高级用法

### 自定义下载选项
如果需要更多下载选项，可以直接使用 yt-dlp：

```bash
# Windows
yt-dlp.exe [选项] [视频链接]

# macOS/Linux
./yt-dlp_macos [选项] [视频链接]
```

常用选项：
- `-f best`：下载最佳质量
- `--format mp4`：指定格式
- `-o "%(title)s.%(ext)s"`：自定义文件名
- `--cookies-from-browser chrome`：从 Chrome 导入 Cookie

### 从源代码修改
如果需要修改界面或功能：
1. 编辑 `main.go`、`config.go` 或 `browserdetect.go` 文件
2. 重新构建：`go build -o gytdlp.exe`
3. 测试运行

### 跨平台构建
```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o gytdlp-windows.exe

# macOS
GOOS=darwin GOARCH=amd64 go build -o gytdlp-macos

# Linux
GOOS=linux GOARCH=amd64 go build -o gytdlp-linux
```

## 开发说明

### 依赖管理
```bash
# 更新 Fyne 依赖
go get fyne.io/fyne/v2@latest

# 更新 archiver 依赖
go get github.com/mholt/archiver/v3@latest

# 清理并重新下载依赖
go mod tidy
```

### 开发环境设置
1. 安装 Go 1.25 或更高版本
2. 安装 Fyne 开发工具：`go install fyne.io/fyne/v2/cmd/fyne@latest`
3. 克隆项目并安装依赖

## 许可证

本项目基于 GNU General Public License v3.0 (GPLv3) 开源。详见 [LICENSE](LICENSE) 文件。

### GPLv3 主要条款
- **自由使用**：可以自由使用、研究、修改和分发本软件
- **开源要求**：任何基于本软件的衍生作品必须以相同的 GPLv3 许可证开源
- **版权声明**：必须保留原始版权声明和许可证文本
- **免责声明**：本软件按"原样"提供，不提供任何明示或暗示的担保

### 为什么选择 GPLv3？
GPLv3 确保软件及其衍生作品始终保持自由和开源，保护用户自由使用、修改和分发软件的权利，同时防止将自由软件专有化。

## 贡献

欢迎提交 Issue 和 Pull Request 来改进项目：

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add some amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 打开 Pull Request

## 免责声明

本工具仅用于个人学习和研究目的。请遵守 YouTube 的服务条款和版权法律。使用者需自行承担使用本工具可能带来的法律风险。

## 更新日志

### v6.0.0 (2026-03-12)
- **新增多语言支持**：
  - 支持简体中文和英文界面
  - 首次运行时自动根据系统语言选择
  - 可在设置中手动切换语言
  - 语言偏好保存到配置文件
- **新增语言管理系统** (`i18n.go`)：
  - 系统语言自动检测
  - JSON格式语言包支持
  - 动态语言切换
- **更新用户界面**：
  - 添加语言选择器
  - 所有界面文本本地化
  - 改进布局以适应新控件

### v5.0.0 (2026-03-12)
- **新增 Cookie 导入功能**：
  - 自动从浏览器导入（支持 Chrome、Edge、Firefox、Brave 等）
  - 手动导入 Cookie 文件（Netscape 格式）
  - 不使用 Cookie 选项
- **新增配置文件管理**：
  - 保存下载路径、格式选项、Cookie 设置
  - 跨平台配置文件位置管理
- **新增浏览器检测模块** (`browserdetect.go`)：
  - 自动检测系统中已安装的浏览器
  - 支持 Windows、macOS、Linux 平台
- **改进工具下载进度显示**：
  - 显示下载速度和完成百分比
  - 更好的错误处理和用户反馈
- **优化用户界面**：
  - 添加 Cookie 相关控件
  - 改进底部提示信息
  - 更好的状态管理

### v4.0.0 (2026-03-11)
- 添加外部工具依赖检测和自动下载功能
- 改进 bun 下载：处理 ZIP 文件，自动解压缩并清理
- 添加 `github.com/mholt/archiver/v3` 依赖支持 ZIP 解压
- 修改工具下载路径：
  - Windows/Linux：工具下载到程序所在目录
  - macOS：工具下载到 `~/Library/Application Support/gytdlp/`
- 将所有跨平台变量改为全局变量，统一管理平台配置
- 修正跨平台 yt-dlp 文件名（macOS: yt-dlp_macos, Linux: yt-dlp_linux）
- 添加"下载/更新工具"按钮，支持手动更新工具

### v3.0.0 (2026-03-11)
- 添加多种下载格式选项：MP4、MKV、音频-only
- 添加下载路径选择和浏览功能
- 添加播放列表检测和确认下载
- 改进日志自动滚动到底部功能
- 集成 bun.exe 作为 JavaScript 运行时支持
- 下载完成后可打开文件夹
- 优化用户界面和用户体验

### v2.0.0 (2026-03-10)
- 添加 Fyne GUI 界面
- 实时日志显示
- 下载状态反馈
- 清空日志功能

### v1.0.0 (2026-03-10)
- 初始控制台版本发布
- 基本的交互式界面
- 集成 yt-dlp 下载功能

## 致谢

- [yt-dlp](https://github.com/yt-dlp/yt-dlp)：强大的视频下载工具
- [Fyne](https://fyne.io/)：优秀的 Go 语言 GUI 框架
- [Deno](https://deno.com/)：JavaScript 运行时
- [archiver](https://github.com/mholt/archiver)：Go 语言压缩/解压库

---

**注意**：本项目是开源学习项目，请合理使用并尊重版权。
