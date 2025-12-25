package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ifan/cloudhub/internal/config"
	"github.com/ifan/cloudhub/internal/storage"
	"github.com/spf13/cobra"
)

var (
	uploadBucket string
	uploadKey    string
	uploadAccount string
)

var uploadCmd = &cobra.Command{
	Use:   "upload <file> [flags]",
	Short: "上传文件到云存储",
	Long: `上传本地文件到指定的云存储 Bucket。

示例:
  cloudhub upload ./myfile.txt -b my-bucket
  cloudhub upload ./myfile.txt -b my-bucket -k path/to/file.txt
  cloudhub upload ./mydir/ -b my-bucket -k backup/`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if err := runUpload(args[0]); err != nil {
			fmt.Fprintf(os.Stderr, "上传失败: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(uploadCmd)
	uploadCmd.Flags().StringVarP(&uploadBucket, "bucket", "b", "", "目标 Bucket 名称 (必需)")
	uploadCmd.Flags().StringVarP(&uploadKey, "key", "k", "", "目标对象 Key (默认使用文件名)")
	uploadCmd.Flags().StringVarP(&uploadAccount, "account", "a", "", "使用的账号名称 (默认使用第一个)")
	uploadCmd.MarkFlagRequired("bucket")
}

func runUpload(filePath string) error {
	cfg := config.Get()
	if len(cfg.Accounts) == 0 {
		return fmt.Errorf("未配置存储账号")
	}

	// 选择账号
	var account *config.Account
	if uploadAccount != "" {
		account = config.GetAccount(uploadAccount)
		if account == nil {
			return fmt.Errorf("账号 '%s' 不存在", uploadAccount)
		}
	} else {
		account = &cfg.Accounts[0]
	}

	// 创建客户端
	client, err := storage.NewClientFromAccount(account)
	if err != nil {
		return fmt.Errorf("创建存储客户端失败: %w", err)
	}

	// 检查文件
	stat, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("无法访问文件: %w", err)
	}

	if stat.IsDir() {
		return uploadDirectory(client, filePath)
	}

	return uploadFile(client, filePath, stat.Size())
}

func uploadFile(client storage.Client, filePath string, size int64) error {
	// 确定目标 key
	key := uploadKey
	if key == "" {
		key = filepath.Base(filePath)
	}

	fmt.Printf("上传: %s -> %s/%s\n", filePath, uploadBucket, key)

	req := storage.UploadRequest{
		Bucket:   uploadBucket,
		Key:      key,
		FilePath: filePath,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	startTime := time.Now()
	lastPrint := time.Now()
	var lastBytes int64

	progress := func(current, total int64) {
		now := time.Now()
		if now.Sub(lastPrint) >= time.Second || current == total {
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

	err := client.UploadObject(ctx, req, progress)
	if err != nil {
		return err
	}

	elapsed := time.Since(startTime)
	avgSpeed := float64(size) / elapsed.Seconds()
	fmt.Printf("\n上传完成! 用时: %v, 平均速度: %s/s\n", elapsed.Round(time.Second), formatSize(int64(avgSpeed)))

	return nil
}

func uploadDirectory(client storage.Client, dirPath string) error {
	prefix := uploadKey
	if prefix != "" && prefix[len(prefix)-1] != '/' {
		prefix += "/"
	}

	fmt.Printf("上传目录: %s -> %s/%s\n", dirPath, uploadBucket, prefix)

	var totalFiles int
	var totalSize int64

	// 先统计
	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			totalFiles++
			totalSize += info.Size()
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("遍历目录失败: %w", err)
	}

	fmt.Printf("共 %d 个文件, 总大小: %s\n", totalFiles, formatSize(totalSize))

	// 上传
	uploadedFiles := 0
	err = filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		// 计算相对路径
		relPath, _ := filepath.Rel(dirPath, path)
		key := prefix + filepath.ToSlash(relPath)

		uploadedFiles++
		fmt.Printf("[%d/%d] 上传: %s\n", uploadedFiles, totalFiles, relPath)

		req := storage.UploadRequest{
			Bucket:   uploadBucket,
			Key:      key,
			FilePath: path,
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()

		return client.UploadObject(ctx, req, nil)
	})

	if err != nil {
		return err
	}

	fmt.Printf("目录上传完成! 共上传 %d 个文件\n", uploadedFiles)
	return nil
}

func formatSize(size int64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
		TB = 1024 * GB
	)

	switch {
	case size >= TB:
		return fmt.Sprintf("%.2f TB", float64(size)/TB)
	case size >= GB:
		return fmt.Sprintf("%.2f GB", float64(size)/GB)
	case size >= MB:
		return fmt.Sprintf("%.2f MB", float64(size)/MB)
	case size >= KB:
		return fmt.Sprintf("%.2f KB", float64(size)/KB)
	default:
		return fmt.Sprintf("%d B", size)
	}
}

