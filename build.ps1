$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    # .syso 会自动链接进 Windows exe，供资源管理器和任务栏读取图标。
    go run ./cmd/icon
    if ($LASTEXITCODE -ne 0) { throw 'Icon generation failed' }
    Push-Location assets
    try {
        windres -i icon.rc -o ../icon_windows_amd64.syso -O coff
        if ($LASTEXITCODE -ne 0) { throw 'Icon resource compilation failed' }
    } finally { Pop-Location }
    # GUI 子系统默认不创建控制台；调试复选框按需创建。
    go build -ldflags '-H=windowsgui' -o gytdlp.exe .
    if ($LASTEXITCODE -ne 0) { throw 'Application build failed' }
} finally { Pop-Location }
