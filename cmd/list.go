package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/ifan/cloudhub/internal/config"
	"github.com/ifan/cloudhub/internal/storage"
	"github.com/spf13/cobra"
)

var (
	listBucket  string
	listPrefix  string
	listAccount string
	listLong    bool
)

var listCmd = &cobra.Command{
	Use:   "ls [flags]",
	Short: "列出云存储中的文件",
	Long: `列出指定 Bucket 中的文件和目录。

示例:
  cloudhub ls -b my-bucket
  cloudhub ls -b my-bucket -p path/to/dir/
  cloudhub ls -b my-bucket -l`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := runList(); err != nil {
			fmt.Fprintf(os.Stderr, "列出失败: %v\n", err)
			os.Exit(1)
		}
	},
}

var bucketsCmd = &cobra.Command{
	Use:   "buckets [flags]",
	Short: "列出所有 Bucket",
	Long: `列出当前账号下的所有 Bucket。

示例:
  cloudhub buckets
  cloudhub buckets -a my-account`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := runBuckets(); err != nil {
			fmt.Fprintf(os.Stderr, "列出失败: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().StringVarP(&listBucket, "bucket", "b", "", "Bucket 名称 (必需)")
	listCmd.Flags().StringVarP(&listPrefix, "prefix", "p", "", "路径前缀")
	listCmd.Flags().StringVarP(&listAccount, "account", "a", "", "使用的账号名称 (默认使用第一个)")
	listCmd.Flags().BoolVarP(&listLong, "long", "l", false, "显示详细信息")
	listCmd.MarkFlagRequired("bucket")

	rootCmd.AddCommand(bucketsCmd)
	bucketsCmd.Flags().StringVarP(&listAccount, "account", "a", "", "使用的账号名称 (默认使用第一个)")
}

func runList() error {
	client, err := getClient(listAccount)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req := storage.ListObjectsRequest{
		Bucket:    listBucket,
		Prefix:    listPrefix,
		Delimiter: "/",
		MaxKeys:   100,
	}

	result, err := client.ListObjects(ctx, req)
	if err != nil {
		return fmt.Errorf("列出对象失败: %w", err)
	}

	// 打印目录
	for _, prefix := range result.CommonPrefixes {
		if listLong {
			fmt.Printf("drwxr-xr-x  -           -                  %s\n", prefix)
		} else {
			fmt.Printf("📁 %s\n", prefix)
		}
	}

	// 打印文件
	for _, obj := range result.Objects {
		if listLong {
			fmt.Printf("-rw-r--r--  %-10s  %s  %s\n",
				formatSize(obj.Size),
				obj.LastModified.Format("2006-01-02 15:04"),
				obj.Key)
		} else {
			fmt.Printf("📄 %s\n", obj.Key)
		}
	}

	// 分页信息
	if result.IsTruncated {
		fmt.Printf("\n... 还有更多内容 (使用 --prefix 查看子目录)\n")
	}

	return nil
}

func runBuckets() error {
	client, account, err := getClientWithAccount(listAccount)
	if err != nil {
		return err
	}

	var buckets []storage.Bucket

	// 尝试从 API 获取 buckets
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	apiBuckets, apiErr := client.ListBuckets(ctx)
	
	if apiErr != nil {
		// API 调用失败，使用配置文件中的 buckets 作为备用
		if len(account.Buckets) == 0 {
			return fmt.Errorf("列出 Bucket 失败: %w (且配置文件中未预设 buckets)", apiErr)
		}
		fmt.Printf("⚠️  无法从 API 获取 Bucket 列表，使用配置文件中的预设值\n\n")
		for _, name := range account.Buckets {
			buckets = append(buckets, storage.Bucket{Name: name})
		}
	} else {
		// API 调用成功，显示所有 buckets
		buckets = apiBuckets
	}

	fmt.Printf("共 %d 个 Bucket:\n\n", len(buckets))
	for _, b := range buckets {
		if b.CreationDate.IsZero() {
			fmt.Printf("🪣 %-30s  (来自配置)\n", b.Name)
		} else {
			fmt.Printf("🪣 %-30s  %s  %s\n",
				b.Name,
				b.CreationDate.Format("2006-01-02"),
				b.Location)
		}
	}

	return nil
}

func getClient(accountName string) (storage.Client, error) {
	client, _, err := getClientWithAccount(accountName)
	return client, err
}

func getClientWithAccount(accountName string) (storage.Client, *config.Account, error) {
	cfg := config.Get()
	if len(cfg.Accounts) == 0 {
		return nil, nil, fmt.Errorf("未配置存储账号")
	}

	var account *config.Account
	if accountName != "" {
		account = config.GetAccount(accountName)
		if account == nil {
			return nil, nil, fmt.Errorf("账号 '%s' 不存在", accountName)
		}
	} else {
		account = &cfg.Accounts[0]
	}

	client, err := storage.NewClientFromAccount(account)
	if err != nil {
		return nil, nil, err
	}
	return client, account, nil
}

