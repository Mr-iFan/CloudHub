package config

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

// Config 全局配置结构
type Config struct {
	Accounts []Account `mapstructure:"accounts"`
	Settings Settings  `mapstructure:"settings"`
}

// Account 存储账号配置
type Account struct {
	Name      string   `mapstructure:"name"`
	Provider  string   `mapstructure:"provider"` // cos | oss | minio
	Endpoint  string   `mapstructure:"endpoint"`
	AccessKey string   `mapstructure:"access_key"`
	SecretKey string   `mapstructure:"secret_key"`
	Buckets   []string `mapstructure:"buckets"` // 可选，限制显示的 bucket
	UseSSL    bool     `mapstructure:"use_ssl"` // MinIO 特有
	Region    string   `mapstructure:"region"`  // 某些服务需要
}

// Settings 全局设置
type Settings struct {
	PageSize        int    `mapstructure:"page_size"`
	DownloadDir     string `mapstructure:"download_dir"`
	MaxConcurrent   int    `mapstructure:"max_concurrent"`
	LogLevel        string `mapstructure:"log_level"`
	DownloadMaxSize string `mapstructure:"download_max_size"` // 下载确认阈值，如: 10MB, 1GB, 500KB
}

var globalConfig *Config

// Load 加载配置文件
func Load(cfgFile string) error {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName(".cloudhub")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
		viper.AddConfigPath("$HOME/.cloudhub")
		viper.AddConfigPath("$HOME/.config/cloudhub")
		viper.AddConfigPath("$HOME/")
	}

	// 设置默认值
	viper.SetDefault("settings.page_size", 100)
	viper.SetDefault("settings.download_dir", "./downloads")
	viper.SetDefault("settings.max_concurrent", 5)
	viper.SetDefault("settings.log_level", "info")

	// 支持环境变量
	viper.SetEnvPrefix("CLOUDHUB")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// 配置文件不存在，使用默认配置
			globalConfig = &Config{
				Accounts: []Account{},
				Settings: Settings{
					PageSize:      100,
					DownloadDir:   "./downloads",
					MaxConcurrent: 5,
					LogLevel:      "info",
				},
			}
			return nil
		}
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	globalConfig = &Config{}
	if err := viper.Unmarshal(globalConfig); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}

	return nil
}

// Get 获取全局配置
func Get() *Config {
	if globalConfig == nil {
		globalConfig = &Config{
			Accounts: []Account{},
			Settings: Settings{
				PageSize:      100,
				DownloadDir:   "./downloads",
				MaxConcurrent: 5,
				LogLevel:      "info",
			},
		}
	}
	return globalConfig
}

// GetAccount 根据名称获取账号配置
func GetAccount(name string) *Account {
	cfg := Get()
	for i := range cfg.Accounts {
		if cfg.Accounts[i].Name == name {
			return &cfg.Accounts[i]
		}
	}
	return nil
}

// GetAccountNames 获取所有账号名称
func GetAccountNames() []string {
	cfg := Get()
	names := make([]string, len(cfg.Accounts))
	for i, acc := range cfg.Accounts {
		names[i] = acc.Name
	}
	return names
}

// ParseSize 解析文件大小字符串，如 "1MB", "1G", "500KB", "1024" 等
// 返回字节数，如果解析失败返回 0
func ParseSize(sizeStr string) int64 {
	if sizeStr == "" {
		return 0
	}

	sizeStr = strings.TrimSpace(strings.ToUpper(sizeStr))

	// 正则匹配数字和单位
	re := regexp.MustCompile(`^(\d+(?:\.\d+)?)\s*(B|KB|K|MB|M|GB|G|TB|T)?$`)
	matches := re.FindStringSubmatch(sizeStr)
	if matches == nil {
		return 0
	}

	value, err := strconv.ParseFloat(matches[1], 64)
	if err != nil {
		return 0
	}

	unit := matches[2]
	var multiplier float64 = 1

	switch unit {
	case "K", "KB":
		multiplier = 1024
	case "M", "MB":
		multiplier = 1024 * 1024
	case "G", "GB":
		multiplier = 1024 * 1024 * 1024
	case "T", "TB":
		multiplier = 1024 * 1024 * 1024 * 1024
	case "B", "":
		multiplier = 1
	}

	return int64(value * multiplier)
}

// GetDownloadMaxSizeBytes 获取下载确认阈值的字节数
// 如果未配置或配置无效，返回 0（表示不需要确认）
func GetDownloadMaxSizeBytes() int64 {
	cfg := Get()
	return ParseSize(cfg.Settings.DownloadMaxSize)
}
