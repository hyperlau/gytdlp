package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/mholt/archiver/v3"
)

// yt-dlp 的 EJS 支持要求 Deno >= 2.3.0；损坏或过旧的运行时会自动重新下载。
func denoSupported(path string) bool {
	path, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, path, "--version")
	hideCommandWindow(command)
	output, err := command.Output()
	if err != nil {
		return false
	}
	fields := strings.Fields(string(output))
	if len(fields) < 2 || fields[0] != "deno" {
		return false
	}
	version := strings.Split(fields[1], ".")
	if len(version) < 2 {
		return false
	}
	major, e1 := strconv.Atoi(version[0])
	minor, e2 := strconv.Atoi(version[1])
	return e1 == nil && e2 == nil && (major > 2 || major == 2 && minor >= 3)
}

// getToolPath 返回工具的完整路径
func getToolPath(filename string) string {
	if platformConfig.ToolsDir == "." {
		return filename
	}
	return filepath.Join(platformConfig.ToolsDir, filename)
}

// downloadYtDlp 下载 yt-dlp
func downloadYtDlp() error {
	return downloadYtDlpWithProgress(nil)
}

// downloadYtDlpWithProgress 下载 yt-dlp，支持进度回调
func downloadYtDlpWithProgress(progressFunc func(downloaded, total int64)) error {
	url := platformConfig.YtDlpDownloadURL
	filename := platformConfig.YtDlpFilename
	filepath := getToolPath(filename)
	if err := downloadFileWithProgress(url, filepath, progressFunc); err != nil {
		return err
	}
	if platformConfig.OS != "windows" {
		return os.Chmod(filepath, 0755)
	}
	return nil
}

// 工具下载日志只记录开始和结果，实时进度单独传给界面。
func downloadToolWithLog(name string, download func(func(int64, int64)) error, logFunc func(string), progress func(string, int64, int64)) error {
	writeLog := func(message string) {
		if logFunc != nil {
			logFunc(message)
		}
	}
	writeLog(fmt.Sprintf(T("messages.tool_download_start"), name))
	callback := func(downloaded, total int64) {
		if progress != nil {
			progress(name, downloaded, total)
		}
	}
	callback(0, 0)
	if err := download(callback); err != nil {
		writeLog(fmt.Sprintf(T("messages.tool_download_failed"), name, err))
		return err
	}
	writeLog(fmt.Sprintf(T("messages.tool_download_complete"), name))
	return nil
}

// findDenoExecutable 在目录中查找 deno 可执行文件
func findDenoExecutable(dir string) (string, error) {
	var denoExecutable string
	var walkErr error

	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			walkErr = err
			return err
		}

		// 检查是否是 deno 可执行文件
		if !info.IsDir() {
			filename := filepath.Base(path)
			// 根据平台检查文件名
			if platformConfig.OS == "windows" {
				if filename == "deno.exe" {
					denoExecutable = path
					return filepath.SkipAll // 找到后停止遍历
				}
			} else {
				if filename == "deno" {
					denoExecutable = path
					return filepath.SkipAll // 找到后停止遍历
				}
			}
		}
		return nil
	})

	if walkErr != nil {
		return "", walkErr
	}

	if denoExecutable == "" {
		return "", fmt.Errorf("在目录 %s 中未找到 deno 可执行文件", dir)
	}

	return denoExecutable, nil
}

// moveDenoToTarget 将 deno 可执行文件移动到目标位置
func moveDenoToTarget(sourcePath, targetPath string) error {
	// 如果目标文件已存在，先删除
	if _, err := os.Stat(targetPath); err == nil {
		os.Remove(targetPath)
	}

	// 打开源文件
	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("打开源文件失败: %v", err)
	}
	defer sourceFile.Close()

	// 创建目标文件
	targetFile, err := os.Create(targetPath)
	if err != nil {
		return fmt.Errorf("创建目标文件失败: %v", err)
	}
	defer targetFile.Close()

	// 复制文件内容
	_, err = io.Copy(targetFile, sourceFile)
	if err != nil {
		return fmt.Errorf("复制文件失败: %v", err)
	}

	// 确保文件写入完成
	err = targetFile.Sync()
	if err != nil {
		return fmt.Errorf("同步文件失败: %v", err)
	}

	// 删除源文件（可选，但为了清理临时文件）
	os.Remove(sourcePath)

	return nil
}

// downloadAndExtractZipWithProgress 下载并解压 ZIP 文件，支持进度回调
func downloadAndExtractZipWithProgress(url, targetDir string, progressFunc func(downloaded, total int64)) error {
	// 创建临时目录用于解压
	tempDir, err := os.MkdirTemp("", "deno-extract-*")
	if err != nil {
		return fmt.Errorf("创建临时目录失败: %v", err)
	}
	defer os.RemoveAll(tempDir) // 清理临时目录

	// 创建临时文件
	tempFile, err := os.CreateTemp("", "deno-download-*.zip")
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %v", err)
	}
	tempFilePath := tempFile.Name()
	defer tempFile.Close()
	defer os.Remove(tempFilePath) // 清理临时文件

	// 使用公共下载函数下载到临时文件
	if err := downloadToWriter(url, tempFile, progressFunc); err != nil {
		return err
	}
	tempFile.Close() // 关闭文件以便解压

	// 解压 ZIP 文件
	zipArchiver := archiver.NewZip()
	err = zipArchiver.Unarchive(tempFilePath, tempDir)
	if err != nil {
		return fmt.Errorf("解压失败: %v", err)
	}

	// 在临时目录中查找 deno 可执行文件
	denoSourcePath, err := findDenoExecutable(tempDir)
	if err != nil {
		return fmt.Errorf("查找 deno 可执行文件失败: %v", err)
	}
	if err := os.Chmod(denoSourcePath, 0755); err != nil {
		return err
	}
	if !denoSupported(denoSourcePath) {
		return fmt.Errorf("Deno >= 2.3.0 is required")
	}

	// 目标路径 - 使用传入的 targetDir 参数
	denoTargetPath := filepath.Join(targetDir, platformConfig.DenoFilename)

	// 移动 deno 可执行文件到目标位置
	err = moveDenoToTarget(denoSourcePath, denoTargetPath)
	if err != nil {
		return fmt.Errorf("移动 deno 文件失败: %v", err)
	}

	// 在非 Windows 系统上添加执行权限
	if platformConfig.OS != "windows" {
		err = os.Chmod(denoTargetPath, 0755)
		if err != nil {
			return fmt.Errorf("设置执行权限失败: %v", err)
		}
	}

	return nil
}

// downloadDeno 下载 deno
func downloadDeno() error {
	return downloadDenoWithProgress(nil)
}

// downloadDenoWithProgress 下载 deno 并支持进度回调
func downloadDenoWithProgress(progressFunc func(downloaded, total int64)) error {
	url := platformConfig.DenoDownloadURL
	targetDir := platformConfig.ToolsDir
	if targetDir == "." {
		// 如果工具目录是当前目录，使用当前目录
		targetDir, _ = os.Getwd()
	}

	return downloadAndExtractZipWithProgress(url, targetDir, progressFunc)
}

// updateDownloadTools 主动更新所有工具，和自动准备共用互斥锁。
func updateDownloadTools(logFunc func(string), progress func(string, int64, int64)) bool {
	toolsCheckMutex.Lock()
	defer toolsCheckMutex.Unlock()
	ok := true
	for _, tool := range []struct {
		name     string
		download func(func(int64, int64)) error
	}{
		{"yt-dlp", downloadYtDlpWithProgress}, {"Deno", downloadDenoWithProgress},
	} {
		if err := downloadToolWithLog(tool.name, tool.download, logFunc, progress); err != nil {
			ok = false
		}
	}
	if err := ensureFFmpeg(true, logFunc, progress); err != nil {
		ok = false
	}
	return ok
}

// checkAndDownloadTools 检查并下载缺失的工具
func checkAndDownloadTools(logFunc func(string), progress func(tool string, downloaded, total int64)) bool {
	// 使用互斥锁保护并发访问
	toolsCheckMutex.Lock()
	defer toolsCheckMutex.Unlock()

	allToolsExist := true

	// 检查 yt-dlp
	ytDlpPath := getToolPath(platformConfig.YtDlpFilename)

	if _, err := os.Stat(ytDlpPath); os.IsNotExist(err) {
		if err := downloadToolWithLog("yt-dlp", downloadYtDlpWithProgress, logFunc, progress); err != nil {
			allToolsExist = false
		}
	}

	// 检查 Deno 及最低支持版本。
	denoPath := getToolPath(platformConfig.DenoFilename)

	if !denoSupported(denoPath) {
		if err := downloadToolWithLog("Deno", downloadDenoWithProgress, logFunc, progress); err != nil {
			allToolsExist = false
		}
	}

	if err := ensureFFmpeg(false, logFunc, progress); err != nil {
		allToolsExist = false
	}
	return allToolsExist
}
