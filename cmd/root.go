package cmd

import (
	"fmt"
	"os"

	"github.com/ifan/cloudhub/internal/config"
	"github.com/ifan/cloudhub/internal/logger"
	"github.com/ifan/cloudhub/internal/tui"
	"github.com/spf13/cobra"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "cloudhub",
	Short: "CloudHub - 多云存储管理工具",
	Long: `CloudHub 是一个基于终端的云存储管理工具，
支持腾讯 COS、阿里 OSS 和 MinIO 等多种对象存储服务。

功能特性：
  - 多账号管理和切换
  - Bucket 浏览和管理
  - 文件/目录浏览、搜索
  - 文件上传和下载（支持分片）
  - 树形目录结构展示`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := runApp(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "配置文件路径 (默认: ./cloudhub.yaml)")
}

func initConfig() {
	if err := config.Load(cfgFile); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: 加载配置文件失败: %v\n", err)
	}

	if err := logger.Init(config.Get().Settings.LogLevel); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: 初始化日志失败: %v\n", err)
	}
}

func runApp() error {
	return tui.Run()
}

