package storage

import (
	"fmt"

	"github.com/ifan/cloudhub/internal/config"
)

// NewClient 根据配置创建存储客户端
func NewClient(cfg ClientConfig) (Client, error) {
	switch cfg.Provider {
	case ProviderOSS:
		return NewOSSClient(cfg)
	case ProviderCOS:
		return NewCOSClient(cfg)
	case ProviderMinIO:
		return NewMinIOClient(cfg)
	default:
		return nil, fmt.Errorf("不支持的存储提供商: %s", cfg.Provider)
	}
}

// NewClientFromAccount 从账号配置创建存储客户端
func NewClientFromAccount(account *config.Account) (Client, error) {
	if account == nil {
		return nil, fmt.Errorf("账号配置为空")
	}

	cfg := ClientConfig{
		Provider:  Provider(account.Provider),
		Endpoint:  account.Endpoint,
		AccessKey: account.AccessKey,
		SecretKey: account.SecretKey,
		Region:    account.Region,
		UseSSL:    account.UseSSL,
	}

	return NewClient(cfg)
}

