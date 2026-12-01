package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"
)

// 编译时将语言资源打包进程序，运行时无需外部 i18n 目录。
//
//go:embed i18n/en.json i18n/zh-CN.json
var languageFiles embed.FS

// LanguageManager 管理多语言支持
type LanguageManager struct {
	currentLang    string
	translations   map[string]map[string]interface{}
	supportedLangs []string
}

// NewLanguageManager 创建新的语言管理器
func NewLanguageManager() *LanguageManager {
	return &LanguageManager{
		currentLang:    "zh-CN", // 默认语言
		translations:   make(map[string]map[string]interface{}),
		supportedLangs: []string{"zh-CN", "en"},
	}
}

// DetectSystemLanguage 检测系统语言
func (lm *LanguageManager) DetectSystemLanguage() string {
	// 获取系统语言环境
	lang := os.Getenv("LANG")
	if lang == "" {
		lang = os.Getenv("LC_ALL")
	}
	if lang == "" {
		lang = os.Getenv("LC_MESSAGES")
	}
	if lang == "" {
		lang = os.Getenv("LANGUAGE")
	}

	// 解析语言代码
	if lang != "" {
		// 提取语言代码（如 zh_CN.UTF-8 -> zh-CN）
		lang = strings.Split(lang, ".")[0]
		lang = strings.Replace(lang, "_", "-", 1)

		// 检查是否支持该语言
		for _, supported := range lm.supportedLangs {
			if strings.HasPrefix(lang, supported) {
				return supported
			}
		}

		// 检查简写形式
		if strings.HasPrefix(lang, "zh") {
			return "zh-CN"
		}
		if strings.HasPrefix(lang, "en") {
			return "en"
		}
	}

	// 根据操作系统区域设置检测
	if runtime.GOOS == "windows" {
		// Windows 系统，尝试通过其他方式检测
		// 这里简化处理，默认返回英文
		return "en"
	}

	// 默认返回中文
	return "zh-CN"
}

// LoadLanguage 加载指定语言
func (lm *LanguageManager) LoadLanguage(langCode string) error {
	// 检查语言是否支持
	supported := false
	for _, supportedLang := range lm.supportedLangs {
		if langCode == supportedLang {
			supported = true
			break
		}
	}

	if !supported {
		return fmt.Errorf("不支持的语言: %s", langCode)
	}

	// embed.FS 使用斜杠路径，直接读取编译进可执行文件的语言资源。
	data, err := languageFiles.ReadFile("i18n/" + langCode + ".json")
	if err != nil {
		return fmt.Errorf("读取语言文件失败: %v", err)
	}

	// 解析JSON
	var translations map[string]interface{}
	if err := json.Unmarshal(data, &translations); err != nil {
		return fmt.Errorf("解析语言文件失败: %v", err)
	}

	lm.translations[langCode] = translations
	lm.currentLang = langCode

	return nil
}

// Get 获取翻译文本
func (lm *LanguageManager) Get(key string, args ...interface{}) string {
	// 分割键路径，如 "app.title"
	keys := strings.Split(key, ".")

	// 从当前语言翻译中查找
	if trans, ok := lm.translations[lm.currentLang]; ok {
		value := lm.navigateMap(trans, keys)
		if value != "" {
			if len(args) > 0 {
				return fmt.Sprintf(value, args...)
			}
			return value
		}
	}

	// 如果找不到，尝试从默认语言（中文）查找
	if lm.currentLang != "zh-CN" {
		if trans, ok := lm.translations["zh-CN"]; ok {
			value := lm.navigateMap(trans, keys)
			if value != "" {
				if len(args) > 0 {
					return fmt.Sprintf(value, args...)
				}
				return value
			}
		}
	}

	// 如果还是找不到，返回键本身
	if len(args) > 0 {
		return fmt.Sprintf(key, args...)
	}
	return key
}

// navigateMap 在嵌套map中导航查找值
func (lm *LanguageManager) navigateMap(m map[string]interface{}, keys []string) string {
	if len(keys) == 0 {
		return ""
	}

	current := m
	for i, key := range keys {
		if i == len(keys)-1 {
			// 最后一个键，应该是字符串值
			if val, ok := current[key]; ok {
				if str, ok := val.(string); ok {
					return str
				}
			}
		} else {
			// 中间键，应该是map
			if val, ok := current[key]; ok {
				if nextMap, ok := val.(map[string]interface{}); ok {
					current = nextMap
				} else {
					return ""
				}
			} else {
				return ""
			}
		}
	}
	return ""
}

// GetCurrentLanguage 获取当前语言
func (lm *LanguageManager) GetCurrentLanguage() string {
	return lm.currentLang
}

// SetLanguage 设置语言
func (lm *LanguageManager) SetLanguage(langCode string) error {
	// 检查是否已加载
	if _, ok := lm.translations[langCode]; !ok {
		// 尝试加载
		if err := lm.LoadLanguage(langCode); err != nil {
			return err
		}
	}
	lm.currentLang = langCode
	return nil
}

// GetSupportedLanguages 获取支持的语言列表
func (lm *LanguageManager) GetSupportedLanguages() []string {
	return lm.supportedLangs
}

// GetLanguageDisplayName 获取语言的显示名称
func (lm *LanguageManager) GetLanguageDisplayName(langCode string) string {
	// 从语言文件中获取显示名称
	if trans, ok := lm.translations[langCode]; ok {
		if ui, ok := trans["ui"].(map[string]interface{}); ok {
			if langOpts, ok := ui["language_options"].(map[string]interface{}); ok {
				if displayName, ok := langOpts[langCode].(string); ok {
					return displayName
				}
			}
		}
	}

	// 默认显示名称
	switch langCode {
	case "zh-CN":
		return "简体中文"
	case "en":
		return "English"
	default:
		return langCode
	}
}

// InitializeLanguage 初始化语言系统
func InitializeLanguage(config Config) (*LanguageManager, error) {
	lm := NewLanguageManager()

	// 加载支持的语言
	for _, lang := range lm.supportedLangs {
		if err := lm.LoadLanguage(lang); err != nil {
			return nil, fmt.Errorf("初始化内置语言 %s 失败: %w", lang, err)
		}
	}

	// 确定要使用的语言
	langToUse := config.Language
	if langToUse == "" {
		// 如果配置中没有设置语言，检测系统语言
		langToUse = lm.DetectSystemLanguage()
	}

	// 设置语言
	if err := lm.SetLanguage(langToUse); err != nil {
		// 如果设置失败，使用默认语言
		if err := lm.SetLanguage("zh-CN"); err != nil {
			return nil, err
		}
	}

	return lm, nil
}

// Tr 全局翻译函数（简化调用）
var i18n *LanguageManager

// InitI18n 初始化全局翻译
func InitI18n(config Config) error {
	var err error
	i18n, err = InitializeLanguage(config)
	return err
}

// T 获取翻译文本（全局函数）
func T(key string, args ...interface{}) string {
	if i18n == nil {
		// 如果未初始化，返回键本身
		if len(args) > 0 {
			return fmt.Sprintf(key, args...)
		}
		return key
	}
	return i18n.Get(key, args...)
}

// GetCurrentLang 获取当前语言代码
func GetCurrentLang() string {
	if i18n == nil {
		return "zh-CN"
	}
	return i18n.GetCurrentLanguage()
}

// SetLanguageGlobal 全局设置语言
func SetLanguageGlobal(langCode string) error {
	if i18n == nil {
		return fmt.Errorf("语言系统未初始化")
	}
	return i18n.SetLanguage(langCode)
}
