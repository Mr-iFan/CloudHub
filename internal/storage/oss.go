package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// OSSClient 阿里云 OSS 客户端
type OSSClient struct {
	client *oss.Client
	config ClientConfig
}

// NewOSSClient 创建 OSS 客户端
func NewOSSClient(cfg ClientConfig) (*OSSClient, error) {
	client, err := oss.New(cfg.Endpoint, cfg.AccessKey, cfg.SecretKey)
	if err != nil {
		return nil, fmt.Errorf("创建 OSS 客户端失败: %w", err)
	}

	return &OSSClient{
		client: client,
		config: cfg,
	}, nil
}

// GetProviderName 获取提供商名称
func (c *OSSClient) GetProviderName() string {
	return "阿里云 OSS"
}

// ListBuckets 列出所有存储桶
func (c *OSSClient) ListBuckets(ctx context.Context) ([]Bucket, error) {
	result, err := c.client.ListBuckets()
	if err != nil {
		return nil, fmt.Errorf("列出 Bucket 失败: %w", err)
	}

	buckets := make([]Bucket, len(result.Buckets))
	for i, b := range result.Buckets {
		buckets[i] = Bucket{
			Name:         b.Name,
			CreationDate: b.CreationDate,
			Location:     b.Location,
		}
	}

	return buckets, nil
}

// ListObjects 列出对象
func (c *OSSClient) ListObjects(ctx context.Context, req ListObjectsRequest) (*ListObjectsResult, error) {
	bucket, err := c.client.Bucket(req.Bucket)
	if err != nil {
		return nil, fmt.Errorf("获取 Bucket 失败: %w", err)
	}

	options := []oss.Option{
		oss.Prefix(req.Prefix),
		oss.Delimiter(req.Delimiter),
		oss.MaxKeys(req.MaxKeys),
	}

	if req.Marker != "" {
		options = append(options, oss.Marker(req.Marker))
	}

	result, err := bucket.ListObjects(options...)
	if err != nil {
		return nil, fmt.Errorf("列出对象失败: %w", err)
	}

	objects := make([]Object, len(result.Objects))
	for i, obj := range result.Objects {
		objects[i] = Object{
			Key:          obj.Key,
			Size:         obj.Size,
			LastModified: obj.LastModified,
			ETag:         strings.Trim(obj.ETag, "\""),
			IsDir:        false,
		}
	}

	// 处理目录前缀
	commonPrefixes := make([]string, len(result.CommonPrefixes))
	for i, prefix := range result.CommonPrefixes {
		commonPrefixes[i] = prefix
	}

	return &ListObjectsResult{
		Objects:        objects,
		CommonPrefixes: commonPrefixes,
		NextMarker:     result.NextMarker,
		IsTruncated:    result.IsTruncated,
		Prefix:         result.Prefix,
	}, nil
}

// DownloadObject 下载对象
func (c *OSSClient) DownloadObject(ctx context.Context, req DownloadRequest, progress ProgressCallback) error {
	bucket, err := c.client.Bucket(req.Bucket)
	if err != nil {
		return fmt.Errorf("获取 Bucket 失败: %w", err)
	}

	// 确保目录存在
	dir := filepath.Dir(req.SavePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	// 获取对象信息以获取大小
	var totalSize int64
	if progress != nil {
		props, err := bucket.GetObjectDetailedMeta(req.Key)
		if err == nil {
			if sizeStr := props.Get("Content-Length"); sizeStr != "" {
				fmt.Sscanf(sizeStr, "%d", &totalSize)
			}
		}
	}

	// 创建目标文件
	file, err := os.Create(req.SavePath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	// 下载对象
	body, err := bucket.GetObject(req.Key)
	if err != nil {
		return fmt.Errorf("下载对象失败: %w", err)
	}
	defer body.Close()

	if progress != nil && totalSize > 0 {
		// 使用进度回调的 writer
		writer := &progressWriter{
			writer:   file,
			total:    totalSize,
			callback: progress,
		}
		_, err = io.Copy(writer, body)
	} else {
		_, err = io.Copy(file, body)
	}

	if err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}

// UploadObject 上传对象
func (c *OSSClient) UploadObject(ctx context.Context, req UploadRequest, progress ProgressCallback) error {
	bucket, err := c.client.Bucket(req.Bucket)
	if err != nil {
		return fmt.Errorf("获取 Bucket 失败: %w", err)
	}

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

	// 大文件使用分片上传 (超过 100MB)
	if size > 100*1024*1024 {
		return c.multipartUpload(bucket, req.Key, req.FilePath, progress)
	}

	// 小文件直接上传
	if progress != nil && size > 0 {
		reader = &progressReader{
			reader:   reader,
			total:    size,
			callback: progress,
		}
	}

	options := []oss.Option{}
	if req.ContentType != "" {
		options = append(options, oss.ContentType(req.ContentType))
	}

	if err := bucket.PutObject(req.Key, reader, options...); err != nil {
		return fmt.Errorf("上传对象失败: %w", err)
	}

	return nil
}

// multipartUpload 分片上传
func (c *OSSClient) multipartUpload(bucket *oss.Bucket, key, filePath string, progress ProgressCallback) error {
	// 使用 OSS SDK 的分片上传功能
	// 每个分片 10MB
	partSize := int64(10 * 1024 * 1024)

	var options []oss.Option
	if progress != nil {
		// 获取文件大小
		stat, err := os.Stat(filePath)
		if err == nil {
			totalSize := stat.Size()
			var uploaded int64
			listener := &ossProgressListener{
				total:    totalSize,
				uploaded: &uploaded,
				callback: progress,
			}
			options = append(options, oss.Progress(listener))
		}
	}

	err := bucket.UploadFile(key, filePath, partSize, options...)
	if err != nil {
		return fmt.Errorf("分片上传失败: %w", err)
	}

	return nil
}

// GetObjectInfo 获取对象信息
func (c *OSSClient) GetObjectInfo(ctx context.Context, bucketName, key string) (*ObjectInfo, error) {
	bucket, err := c.client.Bucket(bucketName)
	if err != nil {
		return nil, fmt.Errorf("获取 Bucket 失败: %w", err)
	}

	props, err := bucket.GetObjectDetailedMeta(key)
	if err != nil {
		return nil, fmt.Errorf("获取对象信息失败: %w", err)
	}

	var size int64
	if sizeStr := props.Get("Content-Length"); sizeStr != "" {
		fmt.Sscanf(sizeStr, "%d", &size)
	}

	return &ObjectInfo{
		Key:         key,
		Size:        size,
		ETag:        strings.Trim(props.Get("ETag"), "\""),
		ContentType: props.Get("Content-Type"),
	}, nil
}

// DeleteObject 删除对象
func (c *OSSClient) DeleteObject(ctx context.Context, bucketName, key string) error {
	bucket, err := c.client.Bucket(bucketName)
	if err != nil {
		return fmt.Errorf("获取 Bucket 失败: %w", err)
	}

	if err := bucket.DeleteObject(key); err != nil {
		return fmt.Errorf("删除对象失败: %w", err)
	}

	return nil
}

// ossProgressListener OSS 进度监听器
type ossProgressListener struct {
	total    int64
	uploaded *int64
	callback ProgressCallback
}

func (l *ossProgressListener) ProgressChanged(event *oss.ProgressEvent) {
	switch event.EventType {
	case oss.TransferDataEvent:
		*l.uploaded += event.RwBytes
		if l.callback != nil {
			l.callback(*l.uploaded, l.total)
		}
	}
}

// progressWriter 带进度回调的 Writer
type progressWriter struct {
	writer   io.Writer
	total    int64
	written  int64
	callback ProgressCallback
}

func (pw *progressWriter) Write(p []byte) (int, error) {
	n, err := pw.writer.Write(p)
	pw.written += int64(n)
	if pw.callback != nil {
		pw.callback(pw.written, pw.total)
	}
	return n, err
}

// progressReader 带进度回调的 Reader
type progressReader struct {
	reader   io.Reader
	total    int64
	read     int64
	callback ProgressCallback
}

func (pr *progressReader) Read(p []byte) (int, error) {
	n, err := pr.reader.Read(p)
	pr.read += int64(n)
	if pr.callback != nil {
		pr.callback(pr.read, pr.total)
	}
	return n, err
}

