package storage

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tencentyun/cos-go-sdk-v5"
)

// COSClient 腾讯云 COS 客户端
type COSClient struct {
	config ClientConfig
}

// NewCOSClient 创建 COS 客户端
func NewCOSClient(cfg ClientConfig) (*COSClient, error) {
	return &COSClient{
		config: cfg,
	}, nil
}

// GetProviderName 获取提供商名称
func (c *COSClient) GetProviderName() string {
	return "腾讯云 COS"
}

// getBucketClient 获取指定 Bucket 的客户端
func (c *COSClient) getBucketClient(bucketName string) *cos.Client {
	// COS URL 格式: https://<bucket>-<appid>.cos.<region>.myqcloud.com
	bucketURL, _ := url.Parse(fmt.Sprintf("https://%s.%s", bucketName, c.config.Endpoint))
	
	baseURL := &cos.BaseURL{BucketURL: bucketURL}
	client := cos.NewClient(baseURL, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  c.config.AccessKey,
			SecretKey: c.config.SecretKey,
		},
	})
	
	return client
}

// getServiceClient 获取服务级别客户端
func (c *COSClient) getServiceClient() *cos.Client {
	serviceURL, _ := url.Parse(fmt.Sprintf("https://service.cos.myqcloud.com"))
	
	baseURL := &cos.BaseURL{ServiceURL: serviceURL}
	client := cos.NewClient(baseURL, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  c.config.AccessKey,
			SecretKey: c.config.SecretKey,
		},
	})
	
	return client
}

// ListBuckets 列出所有存储桶
func (c *COSClient) ListBuckets(ctx context.Context) ([]Bucket, error) {
	client := c.getServiceClient()
	
	result, _, err := client.Service.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("列出 Bucket 失败: %w", err)
	}

	buckets := make([]Bucket, len(result.Buckets))
	for i, b := range result.Buckets {
		creationDate, _ := time.Parse(time.RFC3339, b.CreationDate)
		buckets[i] = Bucket{
			Name:         b.Name,
			CreationDate: creationDate,
			Location:     b.Region,
		}
	}

	return buckets, nil
}

// ListObjects 列出对象
func (c *COSClient) ListObjects(ctx context.Context, req ListObjectsRequest) (*ListObjectsResult, error) {
	client := c.getBucketClient(req.Bucket)

	opt := &cos.BucketGetOptions{
		Prefix:    req.Prefix,
		Delimiter: req.Delimiter,
		Marker:    req.Marker,
		MaxKeys:   req.MaxKeys,
	}

	result, _, err := client.Bucket.Get(ctx, opt)
	if err != nil {
		return nil, fmt.Errorf("列出对象失败: %w", err)
	}

	objects := make([]Object, len(result.Contents))
	for i, obj := range result.Contents {
		lastModified, _ := time.Parse(time.RFC3339, obj.LastModified)
		objects[i] = Object{
			Key:          obj.Key,
			Size:         int64(obj.Size),
			LastModified: lastModified,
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
func (c *COSClient) DownloadObject(ctx context.Context, req DownloadRequest, progress ProgressCallback) error {
	client := c.getBucketClient(req.Bucket)

	// 确保目录存在
	dir := filepath.Dir(req.SavePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	// 获取对象信息以获取大小
	var totalSize int64
	if progress != nil {
		resp, err := client.Object.Head(ctx, req.Key, nil)
		if err == nil {
			totalSize = resp.ContentLength
		}
	}

	// 创建目标文件
	file, err := os.Create(req.SavePath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	// 下载对象
	resp, err := client.Object.Get(ctx, req.Key, nil)
	if err != nil {
		return fmt.Errorf("下载对象失败: %w", err)
	}
	defer resp.Body.Close()

	if progress != nil && totalSize > 0 {
		// 使用进度回调的 writer
		writer := &progressWriter{
			writer:   file,
			total:    totalSize,
			callback: progress,
		}
		_, err = io.Copy(writer, resp.Body)
	} else {
		_, err = io.Copy(file, resp.Body)
	}

	if err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}

// UploadObject 上传对象
func (c *COSClient) UploadObject(ctx context.Context, req UploadRequest, progress ProgressCallback) error {
	client := c.getBucketClient(req.Bucket)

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
	if size > 100*1024*1024 && req.FilePath != "" {
		return c.multipartUpload(ctx, client, req.Key, req.FilePath, progress)
	}

	// 小文件直接上传
	if progress != nil && size > 0 {
		reader = &progressReader{
			reader:   reader,
			total:    size,
			callback: progress,
		}
	}

	opt := &cos.ObjectPutOptions{}
	if req.ContentType != "" {
		opt.ObjectPutHeaderOptions = &cos.ObjectPutHeaderOptions{
			ContentType: req.ContentType,
		}
	}

	_, err := client.Object.Put(ctx, req.Key, reader, opt)
	if err != nil {
		return fmt.Errorf("上传对象失败: %w", err)
	}

	return nil
}

// multipartUpload 分片上传
func (c *COSClient) multipartUpload(ctx context.Context, client *cos.Client, key, filePath string, progress ProgressCallback) error {
	// 使用 COS SDK 的分片上传功能
	opt := &cos.MultiUploadOptions{
		PartSize:       10, // 每个分片 10MB
		ThreadPoolSize: 3,
	}

	if progress != nil {
		stat, err := os.Stat(filePath)
		if err == nil {
			totalSize := stat.Size()
			var uploaded int64
			opt.OptIni = &cos.InitiateMultipartUploadOptions{}
			// COS SDK 有自己的进度回调机制
			_ = totalSize
			_ = uploaded
		}
	}

	_, _, err := client.Object.MultiUpload(ctx, key, filePath, opt)
	if err != nil {
		return fmt.Errorf("分片上传失败: %w", err)
	}

	return nil
}

// GetObjectInfo 获取对象信息
func (c *COSClient) GetObjectInfo(ctx context.Context, bucketName, key string) (*ObjectInfo, error) {
	client := c.getBucketClient(bucketName)

	resp, err := client.Object.Head(ctx, key, nil)
	if err != nil {
		return nil, fmt.Errorf("获取对象信息失败: %w", err)
	}

	return &ObjectInfo{
		Key:         key,
		Size:        resp.ContentLength,
		ETag:        strings.Trim(resp.Header.Get("ETag"), "\""),
		ContentType: resp.Header.Get("Content-Type"),
	}, nil
}

// DeleteObject 删除对象
func (c *COSClient) DeleteObject(ctx context.Context, bucketName, key string) error {
	client := c.getBucketClient(bucketName)

	_, err := client.Object.Delete(ctx, key)
	if err != nil {
		return fmt.Errorf("删除对象失败: %w", err)
	}

	return nil
}

