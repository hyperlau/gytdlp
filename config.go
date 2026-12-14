package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Config 存储应用程序配置
type Config struct {
	DownloadPath   string `json:"download_path"`    // 下载路径
	DownloadOption string `json:"download_option"`  // 下载选项（格式选择）
	CookieOption   string `json:"cookie_option"`    // Cookie导入选项
	CookieFilePath string `json:"cookie_file_path"` // Cookie文件路径
	Language       string `json:"language"`         // 界面语言
	DebugConsole   bool   `json:"debug_console"`    // 控制台调试日志，默认关闭
	ThemeMode      string `json:"theme_mode"`       // system 跟随系统，light 明亮，dark 黑暗
}

// DefaultConfig 返回默认配置
func DefaultConfig() Config {
	return Config{
		DownloadPath:   "", // 将在初始化时设置为默认下载路径
		DownloadOption: "自动选择最佳格式",
		CookieOption:   "不使用 Cookie",
		CookieFilePath: "",
		Language:       "", // 将在初始化时根据系统语言设置
		ThemeMode:      "system",
	}
}

// getConfigPath 返回配置文件路径
func getConfigPath() (string, error) {
	// 根据平台确定配置文件位置
	switch runtime.GOOS {
	case "windows":
		// Windows: 使用应用程序所在目录
		exePath, err := os.Executable()
		if err != nil {
			return "", err
		}
		exeDir := filepath.Dir(exePath)
		configPath := filepath.Join(exeDir, "gytdlp-config.json")
		return configPath, nil
	case "darwin":
		// macOS: 使用 ~/Library/Application Support/gytdlp
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configDir := filepath.Join(home, "Library", "Application Support", "gytdlp")
		if err := os.MkdirAll(configDir, 0755); err != nil {
			return "", err
		}
		return filepath.Join(configDir, "config.json"), nil
	default:
		// Linux 和其他系统: 使用应用程序所在目录
		exePath, err := os.Executable()
		if err != nil {
			return "", err
		}
		exeDir := filepath.Dir(exePath)
		configPath := filepath.Join(exeDir, "gytdlp-config.json")
		return configPath, nil
	}
}

// LoadConfig 加载配置文件
func LoadConfig() (Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return DefaultConfig(), err
	}

	// 检查配置文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// 配置文件不存在，返回默认配置
		return DefaultConfig(), nil
	}

	// 读取配置文件
	data, err := os.ReadFile(configPath)
	if err != nil {
		return DefaultConfig(), fmt.Errorf("读取配置文件失败: %v", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return DefaultConfig(), fmt.Errorf("解析配置文件失败: %v", err)
	}

	return config, nil
}

// SaveConfig 保存配置文件
func SaveConfig(config Config) error {
	configPath, err := getConfigPath()
	if err != nil {
		return fmt.Errorf("获取配置文件路径失败: %v", err)
	}

	// 将配置转换为JSON格式
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %v", err)
	}

	// 写入文件
	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %v", err)
	}

	return nil
}

// SaveConfigWithDefaults 保存配置，如果某些字段为空则使用默认值
func SaveConfigWithDefaults(config Config) error {
	defaultConfig := DefaultConfig()

	// 确保必要字段有值
	if config.DownloadOption == "" {
		config.DownloadOption = defaultConfig.DownloadOption
	}
	if config.CookieOption == "" {
		config.CookieOption = defaultConfig.CookieOption
	}
	if config.Language == "" {
		config.Language = defaultConfig.Language
	}

	return SaveConfig(config)
}
