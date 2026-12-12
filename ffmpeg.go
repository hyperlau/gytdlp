package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// 使用已核实含 FFmpeg 与 ffprobe 的静态发行文件，不需要管理员权限或修改 PATH。
func ffmpegDownloadURLs(goos, arch string) (string, string, error) {
	platform := goos
	if goos == "windows" {
		platform = "win32"
	}
	cpu := arch
	if arch == "amd64" {
		cpu = "x64"
	}
	if !((platform == "win32" && cpu == "x64") || ((platform == "darwin" || platform == "linux") && (cpu == "x64" || cpu == "arm64"))) {
		return "", "", fmt.Errorf("unsupported FFmpeg platform: %s/%s", goos, arch)
	}
	base := "https://github.com/descriptinc/ffmpeg-ffprobe-static/releases/download/b6.1.2-rc.1/"
	return base + "ffmpeg-" + platform + "-" + cpu, base + "ffprobe-" + platform + "-" + cpu, nil
}

func toolFileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}

// 优先使用程序管理的工具；系统已有同目录的完整工具对时直接复用。
func ffmpegLocation() string {
	if platformConfig.FFmpegFilename == "" || platformConfig.FFprobeFilename == "" {
		return ""
	}
	if toolFileExists(getToolPath(platformConfig.FFmpegFilename)) && toolFileExists(getToolPath(platformConfig.FFprobeFilename)) {
		directory, err := filepath.Abs(platformConfig.ToolsDir)
		if err == nil {
			return directory
		}
	}
	encoder, e1 := exec.LookPath(platformConfig.FFmpegFilename)
	probe, e2 := exec.LookPath(platformConfig.FFprobeFilename)
	if e1 == nil && e2 == nil && filepath.Dir(encoder) == filepath.Dir(probe) {
		directory, _ := filepath.Abs(filepath.Dir(encoder))
		return directory
	}
	return ""
}

// 先下载到同目录临时文件，完成后再替换，失败时保留原来的可用工具。
func installFFmpegBinary(url, name string, progress func(int64, int64)) error {
	if url == "" {
		return fmt.Errorf("FFmpeg download URL is unavailable")
	}
	if err := os.MkdirAll(platformConfig.ToolsDir, 0755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(platformConfig.ToolsDir, ".ffmpeg-download-*")
	if err != nil {
		return err
	}
	temporary := temp.Name()
	defer os.Remove(temporary)
	if err = downloadToWriter(url, temp, progress); err != nil {
		temp.Close()
		return err
	}
	if err = temp.Sync(); err != nil {
		temp.Close()
		return err
	}
	if err = temp.Close(); err != nil {
		return err
	}
	if !toolFileExists(temporary) {
		return fmt.Errorf("empty FFmpeg download")
	}
	if err = os.Chmod(temporary, 0755); err != nil {
		return err
	}
	destination := getToolPath(name)
	// Windows Rename 不覆盖已有文件，使用备份实现失败回滚。
	if _, err = os.Stat(destination); err == nil {
		backup, err := os.CreateTemp(platformConfig.ToolsDir, ".ffmpeg-backup-*")
		if err != nil {
			return err
		}
		backupPath := backup.Name()
		backup.Close()
		os.Remove(backupPath)
		if err = os.Rename(destination, backupPath); err != nil {
			return err
		}
		if err = os.Rename(temporary, destination); err != nil {
			if restoreErr := os.Rename(backupPath, destination); restoreErr != nil {
				return fmt.Errorf("%v; restoring previous tool: %v", err, restoreErr)
			}
			return err
		}
		return os.Remove(backupPath)
	}
	return os.Rename(temporary, destination)
}

func ensureFFmpeg(force bool, logFunc func(string), progress func(string, int64, int64)) error {
	if !force && ffmpegLocation() != "" {
		return nil
	}
	for _, tool := range []struct{ name, url, label string }{
		{platformConfig.FFmpegFilename, platformConfig.FFmpegDownloadURL, "FFmpeg"},
		{platformConfig.FFprobeFilename, platformConfig.FFprobeDownloadURL, "ffprobe"},
	} {
		if !force && toolFileExists(getToolPath(tool.name)) {
			continue
		}
		download := func(callback func(int64, int64)) error {
			if tool.name == "" {
				return fmt.Errorf("FFmpeg platform configuration is missing")
			}
			return installFFmpegBinary(tool.url, tool.name, callback)
		}
		if err := downloadToolWithLog(tool.label, download, logFunc, progress); err != nil {
			return fmt.Errorf("%s: %w", tool.label, err)
		}
	}
	return nil
}
