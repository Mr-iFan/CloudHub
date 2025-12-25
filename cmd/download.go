package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ifan/cloudhub/internal/config"
	"github.com/ifan/cloudhub/internal/storage"
	"github.com/spf13/cobra"
)

var (
	downloadBucket  string
	downloadOutput  string
	downloadAccount string
)

var downloadCmd = &cobra.Command{
	Use:   "download <key> [flags]",
	Short: "从云存储下载文件",
	Long: `从指定的云存储 Bucket 下载文件或目录。

示例:
  cloudhub download path/to/file.txt -b my-bucket
  cloudhub download path/to/file.txt -b my-bucket -o ./local/file.txt
  cloudhub download path/to/dir/ -b my-bucket -o ./local/`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if err := runDownload(args[0]); err != nil {
			fmt.Fprintf(os.Stderr, "下载失败: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(downloadCmd)
	downloadCmd.Flags().StringVarP(&downloadBucket, "bucket", "b", "", "源 Bucket 名称 (必需)")
	downloadCmd.Flags().StringVarP(&downloadOutput, "output", "o", "", "本地保存路径 (默认使用文件名)")
	downloadCmd.Flags().StringVarP(&downloadAccount, "account", "a", "", "使用的账号名称 (默认使用第一个)")
	downloadCmd.MarkFlagRequired("bucket")
}

func runDownload(key string) error {
	cfg := config.Get()
	if len(cfg.Accounts) == 0 {
		return fmt.Errorf("未配置存储账号")
	}

	// 选择账号
	var account *config.Account
	if downloadAccount != "" {
		account = config.GetAccount(downloadAccount)
		if account == nil {
			return fmt.Errorf("账号 '%s' 不存在", downloadAccount)
		}
	} else {
		account = &cfg.Accounts[0]
	}

	// 创建客户端
	client, err := storage.NewClientFromAccount(account)
	if err != nil {
		return fmt.Errorf("创建存储客户端失败: %w", err)
	}

	// 检查是否是目录（以 / 结尾）
	if strings.HasSuffix(key, "/") {
		return downloadDirectory(client, key)
	}

	return downloadFile(client, key)
}

func downloadFile(client storage.Client, key string) error {
	// 确定保存路径
	savePath := downloadOutput
	if savePath == "" {
		savePath = filepath.Base(key)
	}

	// 如果输出路径是目录，则使用原文件名
	stat, err := os.Stat(savePath)
	if err == nil && stat.IsDir() {
		savePath = filepath.Join(savePath, filepath.Base(key))
	}

	fmt.Printf("下载: %s/%s -> %s\n", downloadBucket, key, savePath)

	// 获取文件大小
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	info, err := client.GetObjectInfo(ctx, downloadBucket, key)
	cancel()

	var totalSize int64
	if err == nil {
		totalSize = info.Size
	}

	req := storage.DownloadRequest{
		Bucket:   downloadBucket,
		Key:      key,
		SavePath: savePath,
	}

	ctx, cancel = context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	startTime := time.Now()
	lastPrint := time.Now()
	var lastBytes int64

	progress := func(current, total int64) {
		now := time.Now()
		if now.Sub(lastPrint) >= time.Second || current == total {
			if total == 0 {
				total = totalSize
			}
			percent := float64(current) / float64(total) * 100
			speed := float64(current-lastBytes) / now.Sub(lastPrint).Seconds()
			fmt.Printf("\r进度: %.1f%% (%s/%s) 速度: %s/s     ",
				percent,
				formatSize(current),
				formatSize(total),
				formatSize(int64(speed)))
			lastPrint = now
			lastBytes = current
		}
	}

	err = client.DownloadObject(ctx, req, progress)
	if err != nil {
		return err
	}

	elapsed := time.Since(startTime)
	if totalSize > 0 {
		avgSpeed := float64(totalSize) / elapsed.Seconds()
		fmt.Printf("\n下载完成! 用时: %v, 平均速度: %s/s\n", elapsed.Round(time.Second), formatSize(int64(avgSpeed)))
	} else {
		fmt.Printf("\n下载完成! 用时: %v\n", elapsed.Round(time.Second))
	}

	return nil
}

func downloadDirectory(client storage.Client, prefix string) error {
	outputDir := downloadOutput
	if outputDir == "" {
		outputDir = "."
	}

	fmt.Printf("下载目录: %s/%s -> %s\n", downloadBucket, prefix, outputDir)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	// 列出所有对象
	var marker string
	var totalFiles int
	var downloadedFiles int

	for {
		req := storage.ListObjectsRequest{
			Bucket:    downloadBucket,
			Prefix:    prefix,
			Delimiter: "",
			MaxKeys:   1000,
			Marker:    marker,
		}

		result, err := client.ListObjects(ctx, req)
		if err != nil {
			return fmt.Errorf("列出对象失败: %w", err)
		}

		totalFiles += len(result.Objects)

		for _, obj := range result.Objects {
			// 计算本地路径
			relativePath := strings.TrimPrefix(obj.Key, prefix)
			localPath := filepath.Join(outputDir, relativePath)

			// 创建目录
			if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
				return fmt.Errorf("创建目录失败: %w", err)
			}

			downloadedFiles++
			fmt.Printf("[%d] 下载: %s\n", downloadedFiles, relativePath)

			downloadReq := storage.DownloadRequest{
				Bucket:   downloadBucket,
				Key:      obj.Key,
				SavePath: localPath,
			}

			if err := client.DownloadObject(ctx, downloadReq, nil); err != nil {
				return fmt.Errorf("下载 %s 失败: %w", obj.Key, err)
			}
		}

		if !result.IsTruncated {
			break
		}
		marker = result.NextMarker
	}

	fmt.Printf("目录下载完成! 共下载 %d 个文件\n", downloadedFiles)
	return nil
}

