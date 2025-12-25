package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// MinIOClient MinIO 客户端
type MinIOClient struct {
	client *minio.Client
	config ClientConfig
}

// NewMinIOClient 创建 MinIO 客户端
func NewMinIOClient(cfg ClientConfig) (*MinIOClient, error) {
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("创建 MinIO 客户端失败: %w", err)
	}

	return &MinIOClient{
		client: client,
		config: cfg,
	}, nil
}

// GetProviderName 获取提供商名称
func (c *MinIOClient) GetProviderName() string {
	return "MinIO"
}

// ListBuckets 列出所有存储桶
func (c *MinIOClient) ListBuckets(ctx context.Context) ([]Bucket, error) {
	bucketInfos, err := c.client.ListBuckets(ctx)
	if err != nil {
		return nil, fmt.Errorf("列出 Bucket 失败: %w", err)
	}

	buckets := make([]Bucket, len(bucketInfos))
	for i, b := range bucketInfos {
		buckets[i] = Bucket{
			Name:         b.Name,
			CreationDate: b.CreationDate,
		}
	}

	return buckets, nil
}

// ListObjects 列出对象
func (c *MinIOClient) ListObjects(ctx context.Context, req ListObjectsRequest) (*ListObjectsResult, error) {
	opts := minio.ListObjectsOptions{
		Prefix:    req.Prefix,
		Recursive: req.Delimiter == "", // 如果没有 delimiter 则递归
	}

	// MinIO ListObjects 返回 channel，我们需要收集结果
	objectCh := c.client.ListObjects(ctx, req.Bucket, opts)

	var objects []Object
	var commonPrefixes []string
	count := 0
	startCollecting := req.Marker == ""
	nextMarker := ""

	for obj := range objectCh {
		if obj.Err != nil {
			return nil, fmt.Errorf("列出对象失败: %w", obj.Err)
		}

		// 处理分页
		if !startCollecting {
			if obj.Key == req.Marker {
				startCollecting = true
			}
			continue
		}

		// 检查是否是目录（以 / 结尾或只是前缀）
		if req.Delimiter != "" && strings.Contains(strings.TrimPrefix(obj.Key, req.Prefix), req.Delimiter) {
			// 这是一个子目录
			prefix := req.Prefix + strings.Split(strings.TrimPrefix(obj.Key, req.Prefix), req.Delimiter)[0] + req.Delimiter
			// 去重
			found := false
			for _, p := range commonPrefixes {
				if p == prefix {
					found = true
					break
				}
			}
			if !found {
				commonPrefixes = append(commonPrefixes, prefix)
			}
			continue
		}

		objects = append(objects, Object{
			Key:          obj.Key,
			Size:         obj.Size,
			LastModified: obj.LastModified,
			ETag:         strings.Trim(obj.ETag, "\""),
			ContentType:  obj.ContentType,
			IsDir:        strings.HasSuffix(obj.Key, "/"),
		})

		count++
		if req.MaxKeys > 0 && count >= req.MaxKeys {
			nextMarker = obj.Key
			break
		}
	}

	return &ListObjectsResult{
		Objects:        objects,
		CommonPrefixes: commonPrefixes,
		NextMarker:     nextMarker,
		IsTruncated:    nextMarker != "",
		Prefix:         req.Prefix,
	}, nil
}

// DownloadObject 下载对象
func (c *MinIOClient) DownloadObject(ctx context.Context, req DownloadRequest, progress ProgressCallback) error {
	// 确保目录存在
	dir := filepath.Dir(req.SavePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	// 获取对象信息以获取大小
	var totalSize int64
	if progress != nil {
		stat, err := c.client.StatObject(ctx, req.Bucket, req.Key, minio.StatObjectOptions{})
		if err == nil {
			totalSize = stat.Size
		}
	}

	// 创建目标文件
	file, err := os.Create(req.SavePath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	// 下载对象
	obj, err := c.client.GetObject(ctx, req.Bucket, req.Key, minio.GetObjectOptions{})
	if err != nil {
		return fmt.Errorf("下载对象失败: %w", err)
	}
	defer obj.Close()

	if progress != nil && totalSize > 0 {
		// 使用进度回调的 writer
		writer := &progressWriter{
			writer:   file,
			total:    totalSize,
			callback: progress,
		}
		_, err = io.Copy(writer, obj)
	} else {
		_, err = io.Copy(file, obj)
	}

	if err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}

// UploadObject 上传对象
func (c *MinIOClient) UploadObject(ctx context.Context, req UploadRequest, progress ProgressCallback) error {
	var reader io.Reader
	var size int64

	if req.FilePath != "" {
		// 从文件上传
		file, err := os.Open(req.FilePath)
		if err != nil {
			return fmt.Errorf("打开文件失败: %w", err)
		}
		defer file.Close()

		stat, err := file.Stat()
		if err != nil {
			return fmt.Errorf("获取文件信息失败: %w", err)
		}
		size = stat.Size()
		reader = file
	} else if req.Reader != nil {
		reader = req.Reader
		size = req.Size
	} else {
		return fmt.Errorf("未指定上传源")
	}

	// MinIO SDK 自动处理分片上传
	opts := minio.PutObjectOptions{}
	if req.ContentType != "" {
		opts.ContentType = req.ContentType
	}

	// 设置进度回调
	if progress != nil && size > 0 {
		opts.Progress = &minioProgressReader{
			total:    size,
			callback: progress,
		}
	}

	_, err := c.client.PutObject(ctx, req.Bucket, req.Key, reader, size, opts)
	if err != nil {
		return fmt.Errorf("上传对象失败: %w", err)
	}

	return nil
}

// GetObjectInfo 获取对象信息
func (c *MinIOClient) GetObjectInfo(ctx context.Context, bucketName, key string) (*ObjectInfo, error) {
	stat, err := c.client.StatObject(ctx, bucketName, key, minio.StatObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("获取对象信息失败: %w", err)
	}

	metadata := make(map[string]string)
	for k, v := range stat.UserMetadata {
		metadata[k] = v
	}

	return &ObjectInfo{
		Key:          stat.Key,
		Size:         stat.Size,
		LastModified: stat.LastModified,
		ETag:         strings.Trim(stat.ETag, "\""),
		ContentType:  stat.ContentType,
		Metadata:     metadata,
	}, nil
}

// DeleteObject 删除对象
func (c *MinIOClient) DeleteObject(ctx context.Context, bucketName, key string) error {
	err := c.client.RemoveObject(ctx, bucketName, key, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("删除对象失败: %w", err)
	}

	return nil
}

// minioProgressReader MinIO 进度读取器
type minioProgressReader struct {
	total    int64
	read     int64
	callback ProgressCallback
}

func (pr *minioProgressReader) Read(p []byte) (int, error) {
	return 0, io.EOF // 这个不会被调用，MinIO 用它来追踪进度
}

func (pr *minioProgressReader) Write(p []byte) (int, error) {
	n := len(p)
	pr.read += int64(n)
	if pr.callback != nil {
		pr.callback(pr.read, pr.total)
	}
	return n, nil
}

