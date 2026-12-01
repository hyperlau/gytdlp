package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/mholt/archiver/v3"
)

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
	return downloadFileWithProgress(url, filepath, progressFunc)
}

// findBunExecutable 在目录中查找 bun 可执行文件
func findBunExecutable(dir string) (string, error) {
	var bunExecutable string
	var walkErr error

	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			walkErr = err
			return err
		}

		// 检查是否是 bun 可执行文件
		if !info.IsDir() {
			filename := filepath.Base(path)
			// 根据平台检查文件名
			if platformConfig.OS == "windows" {
				if filename == "bun.exe" {
					bunExecutable = path
					return filepath.SkipAll // 找到后停止遍历
				}
			} else {
				if filename == "bun" {
					bunExecutable = path
					return filepath.SkipAll // 找到后停止遍历
				}
			}
		}
		return nil
	})

	if walkErr != nil {
		return "", walkErr
	}

	if bunExecutable == "" {
		return "", fmt.Errorf("在目录 %s 中未找到 bun 可执行文件", dir)
	}

	return bunExecutable, nil
}

// moveBunToTarget 将 bun 可执行文件移动到目标位置
func moveBunToTarget(sourcePath, targetPath string) error {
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
	tempDir, err := os.MkdirTemp("", "bun-extract-*")
	if err != nil {
		return fmt.Errorf("创建临时目录失败: %v", err)
	}
	defer os.RemoveAll(tempDir) // 清理临时目录

	// 创建临时文件
	tempFile, err := os.CreateTemp("", "bun-download-*.zip")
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

	// 在临时目录中查找 bun 可执行文件
	bunSourcePath, err := findBunExecutable(tempDir)
	if err != nil {
		return fmt.Errorf("查找 bun 可执行文件失败: %v", err)
	}

	// 目标路径 - 使用传入的 targetDir 参数
	bunTargetPath := filepath.Join(targetDir, platformConfig.BunFilename)

	// 移动 bun 可执行文件到目标位置
	err = moveBunToTarget(bunSourcePath, bunTargetPath)
	if err != nil {
		return fmt.Errorf("移动 bun 文件失败: %v", err)
	}

	// 在非 Windows 系统上添加执行权限
	if platformConfig.OS != "windows" {
		err = os.Chmod(bunTargetPath, 0755)
		if err != nil {
			return fmt.Errorf("设置执行权限失败: %v", err)
		}
	}

	return nil
}

// downloadBun 下载 bun
func downloadBun() error {
	return downloadBunWithProgress(nil)
}

// downloadBunWithProgress 下载 bun 并支持进度回调
func downloadBunWithProgress(progressFunc func(downloaded, total int64)) error {
	url := platformConfig.BunDownloadURL
	targetDir := platformConfig.ToolsDir
	if targetDir == "." {
		// 如果工具目录是当前目录，使用当前目录
		targetDir, _ = os.Getwd()
	}

	return downloadAndExtractZipWithProgress(url, targetDir, progressFunc)
}

// checkAndDownloadTools 检查并下载缺失的工具
func checkAndDownloadTools(logFunc func(string), progress func(tool string, downloaded, total int64)) bool {
	toolProgress := func(tool string) func(int64, int64) {
		return func(downloaded, total int64) {
			if progress != nil {
				progress(tool, downloaded, total)
			}
		}
	}
	// 使用互斥锁保护并发访问
	toolsCheckMutex.Lock()
	defer toolsCheckMutex.Unlock()

	allToolsExist := true

	// 检查 yt-dlp
	ytDlpPath := getToolPath(platformConfig.YtDlpFilename)

	if _, err := os.Stat(ytDlpPath); os.IsNotExist(err) {
		logFunc("yt-dlp 未找到，正在下载...")
		toolProgress("yt-dlp")(0, 0)
		if err := downloadYtDlpWithProgress(toolProgress("yt-dlp")); err != nil {
			logFunc(fmt.Sprintf("下载 yt-dlp 失败: %v", err))
			allToolsExist = false
		} else {
			logFunc("yt-dlp 下载完成")
			// 在非 Windows 系统上添加执行权限
			if platformConfig.OS != "windows" {
				os.Chmod(ytDlpPath, 0755)
			}
		}
	}

	// 检查 bun
	bunPath := getToolPath(platformConfig.BunFilename)

	if _, err := os.Stat(bunPath); os.IsNotExist(err) {
		logFunc("bun 未找到，正在下载...")
		toolProgress("Bun")(0, 0)
		if err := downloadBunWithProgress(toolProgress("Bun")); err != nil {
			logFunc(fmt.Sprintf("下载 bun 失败: %v", err))
			allToolsExist = false
		} else {
			logFunc("bun 下载完成")
			// 在非 Windows 系统上添加执行权限
			if platformConfig.OS != "windows" {
				os.Chmod(bunPath, 0755)
			}
		}
	}

	return allToolsExist
}
