package storage

import (
	"context"
	"io"
	"time"
)

// Provider 存储服务提供商
type Provider string

const (
	ProviderOSS   Provider = "oss"
	ProviderCOS   Provider = "cos"
	ProviderMinIO Provider = "minio"
)

// Bucket 存储桶信息
type Bucket struct {
	Name         string    `json:"name"`
	CreationDate time.Time `json:"creation_date"`
	Location     string    `json:"location,omitempty"`
}

// Object 对象信息
type Object struct {
	Key          string    `json:"key"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
	ETag         string    `json:"etag,omitempty"`
	ContentType  string    `json:"content_type,omitempty"`
	IsDir        bool      `json:"is_dir"`
}

// ListObjectsRequest 列出对象请求参数
type ListObjectsRequest struct {
	Bucket    string `json:"bucket"`
	Prefix    string `json:"prefix"`
	Delimiter string `json:"delimiter"` // 通常为 "/"
	Marker    string `json:"marker"`    // 分页游标
	MaxKeys   int    `json:"max_keys"`  // 分页大小
}

// ListObjectsResult 列出对象结果
type ListObjectsResult struct {
	Objects       []Object `json:"objects"`
	CommonPrefixes []string `json:"common_prefixes"` // 目录前缀
	NextMarker    string   `json:"next_marker"`
	IsTruncated   bool     `json:"is_truncated"`
	Prefix        string   `json:"prefix"`
}

// DownloadRequest 下载请求参数
type DownloadRequest struct {
	Bucket   string `json:"bucket"`
	Key      string `json:"key"`
	SavePath string `json:"save_path"`
}

// UploadRequest 上传请求参数
type UploadRequest struct {
	Bucket      string    `json:"bucket"`
	Key         string    `json:"key"`
	FilePath    string    `json:"file_path,omitempty"`    // 本地文件路径
	Reader      io.Reader `json:"-"`                      // 或者直接提供 Reader
	Size        int64     `json:"size,omitempty"`         // 文件大小
	ContentType string    `json:"content_type,omitempty"` // MIME 类型
}

// ProgressCallback 进度回调函数
type ProgressCallback func(current, total int64)

// ObjectInfo 对象详细信息
type ObjectInfo struct {
	Key          string            `json:"key"`
	Size         int64             `json:"size"`
	LastModified time.Time         `json:"last_modified"`
	ETag         string            `json:"etag"`
	ContentType  string            `json:"content_type"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// Client 存储客户端接口
type Client interface {
	// ListBuckets 列出所有存储桶
	ListBuckets(ctx context.Context) ([]Bucket, error)

	// ListObjects 列出对象
	ListObjects(ctx context.Context, req ListObjectsRequest) (*ListObjectsResult, error)

	// DownloadObject 下载对象
	DownloadObject(ctx context.Context, req DownloadRequest, progress ProgressCallback) error

	// UploadObject 上传对象
	UploadObject(ctx context.Context, req UploadRequest, progress ProgressCallback) error

	// GetObjectInfo 获取对象信息
	GetObjectInfo(ctx context.Context, bucket, key string) (*ObjectInfo, error)

	// DeleteObject 删除对象
	DeleteObject(ctx context.Context, bucket, key string) error

	// GetProviderName 获取提供商名称
	GetProviderName() string
}

// ClientConfig 客户端配置
type ClientConfig struct {
	Provider  Provider `json:"provider"`
	Endpoint  string   `json:"endpoint"`
	AccessKey string   `json:"access_key"`
	SecretKey string   `json:"secret_key"`
	Region    string   `json:"region,omitempty"`
	UseSSL    bool     `json:"use_ssl"`
}

