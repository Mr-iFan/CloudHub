# CloudHub

CloudHub 是一个基于终端的多云存储管理工具，支持腾讯云 COS、阿里云 OSS 和 MinIO 等多种对象存储服务。提供直观的 TUI（终端用户界面）和强大的命令行工具，让您轻松管理云端文件。

## ✨ 功能特性

### 核心功能
- **多账号管理**：支持配置和切换多个云存储账号
- **Bucket 管理**：列出、切换、过滤 Bucket，支持配置文件预设
- **文件浏览**：树形目录结构展示，分页显示，支持快速导航
- **文件操作**：
  - 上传文件和目录（支持分片上传大文件）
  - 下载文件和目录（支持批量下载）
  - 删除文件（支持批量删除）
- **搜索过滤**：支持按文件名实时搜索过滤
- **任务队列**：查看和管理上传/下载任务进度
- **路径跳转**：快速跳转到指定路径
- **文件详情**：查看文件大小、修改时间等详细信息

### 命令行工具
- `upload` - 上传文件或目录到云存储
- `download` - 从云存储下载文件或目录
- `ls` - 列出 Bucket 中的文件和目录
- `buckets` - 列出所有 Bucket

## 📦 安装

### 从源码安装

```bash
git clone https://github.com/ifan/cloudhub.git
cd cloudhub
go build -o cloudhub .
```

### 使用 Go 安装

```bash
go install github.com/ifan/cloudhub@latest
```

### 系统要求

- Go 1.23.0 或更高版本
- 支持 ANSI 颜色的终端

## ⚙️ 配置

### 1. 创建配置文件

复制配置文件示例：

```bash
cp cloudhub.yaml.example cloudhub.yaml
```

配置文件支持以下位置（按优先级）：
- 当前目录：`./cloudhub.yaml`
- 用户目录：`~/.cloudhub/cloudhub.yaml` 或 `~/.config/cloudhub/cloudhub.yaml`
- 用户主目录：`~/.cloudhub.yaml`

### 2. 配置账号信息

编辑 `cloudhub.yaml`，添加你的云存储账号信息：

```yaml
accounts:
  # 阿里云 OSS 账号示例
  - name: aliyun-prod
    provider: oss           # 存储厂商: cos | oss | minio
    endpoint: oss-cn-hangzhou.aliyuncs.com
    access_key: YOUR_ACCESS_KEY
    secret_key: YOUR_SECRET_KEY
    region: cn-hangzhou    # 可选，某些服务需要
    buckets:                # 可选，限制显示的 bucket 列表
      - my-bucket
      - my-backup

  # 腾讯云 COS 账号示例
  - name: tencent-dev
    provider: cos
    endpoint: cos.ap-guangzhou.myqcloud.com
    access_key: YOUR_ACCESS_KEY
    secret_key: YOUR_SECRET_KEY
    buckets:
      - bucket-1
      - bucket-2

  # MinIO 账号示例
  - name: local-minio
    provider: minio
    endpoint: localhost:9000
    access_key: minioadmin
    secret_key: minioadmin
    use_ssl: false          # MinIO 特有配置，是否使用 SSL

# 全局设置
settings:
  page_size: 100            # 每页显示的对象数量
  download_dir: ./downloads # 默认下载目录
  max_concurrent: 5         # 最大并发上传/下载数
  log_level: info           # 日志级别: debug | info | warn | error
  download_max_size: 10MB   # 下载确认阈值，超过此大小需确认，支持: B, KB, MB, GB, TB (留空则不需确认)
```

### 3. 配置说明

#### 账号配置字段

| 字段 | 说明 | 必需 | 示例 |
|------|------|------|------|
| `name` | 账号名称（用于切换账号） | ✅ | `aliyun-prod` |
| `provider` | 存储服务提供商 | ✅ | `cos` / `oss` / `minio` |
| `endpoint` | 服务端点地址 | ✅ | `oss-cn-hangzhou.aliyuncs.com` |
| `access_key` | 访问密钥 ID | ✅ | `YOUR_ACCESS_KEY` |
| `secret_key` | 访问密钥 Secret | ✅ | `YOUR_SECRET_KEY` |
| `buckets` | 预设 Bucket 列表 | ❌ | `["bucket1", "bucket2"]` |
| `use_ssl` | 是否使用 SSL（仅 MinIO） | ❌ | `true` / `false` |
| `region` | 区域（某些服务需要） | ❌ | `cn-hangzhou` |

#### 全局设置字段

| 字段 | 说明 | 默认值 |
|------|------|--------|
| `page_size` | 每页显示的对象数量 | `100` |
| `download_dir` | 默认下载目录 | `./downloads` |
| `max_concurrent` | 最大并发上传/下载数 | `5` |
| `log_level` | 日志级别 | `info` |
| `download_max_size` | 下载确认阈值 | 无（不限制） |

## 🚀 使用

### TUI 模式（推荐）

启动交互式界面：

```bash
# 使用默认配置文件
cloudhub

# 指定配置文件
cloudhub --config /path/to/config.yaml
```

### 命令行模式

#### 上传文件

```bash
# 上传单个文件
cloudhub upload ./myfile.txt -b my-bucket

# 上传文件到指定路径
cloudhub upload ./myfile.txt -b my-bucket -k path/to/file.txt

# 上传整个目录
cloudhub upload ./mydir/ -b my-bucket -k backup/

# 指定账号
cloudhub upload ./myfile.txt -b my-bucket -a aliyun-prod
```

#### 下载文件

```bash
# 下载单个文件
cloudhub download path/to/file.txt -b my-bucket

# 下载到指定路径
cloudhub download path/to/file.txt -b my-bucket -o ./local/file.txt

# 下载整个目录
cloudhub download path/to/dir/ -b my-bucket -o ./local/

# 指定账号
cloudhub download path/to/file.txt -b my-bucket -a aliyun-prod
```

#### 列出文件

```bash
# 列出 Bucket 根目录
cloudhub ls -b my-bucket

# 列出指定路径
cloudhub ls -b my-bucket -p path/to/dir/

# 显示详细信息
cloudhub ls -b my-bucket -l

# 指定账号
cloudhub ls -b my-bucket -a aliyun-prod
```

#### 列出 Bucket

```bash
# 列出所有 Bucket
cloudhub buckets

# 指定账号
cloudhub buckets -a aliyun-prod
```

## ⌨️ TUI 快捷键

### 导航

| 按键 | 功能 |
|------|------|
| `↑` / `k` | 上移 |
| `↓` / `j` | 下移 |
| `←` / `h` | 上一页 |
| `→` / `l` | 下一页 |
| `PgUp` / `Ctrl+U` | 上翻页 |
| `PgDn` / `Ctrl+D` | 下翻页 |
| `Home` | 跳转到首项 |
| `End` / `G` | 跳转到末项 |
| `Enter` | 进入目录/确认 |
| `Backspace` / `b` | 返回上级目录 |
| `Tab` | 切换面板（树形视图/文件列表） |

### 选择

| 按键 | 功能 |
|------|------|
| `Space` | 选择/取消选择当前项 |
| `Ctrl+A` | 全选/取消全选 |

### 功能操作

| 按键 | 功能 |
|------|------|
| `d` | 下载选中项 |
| `u` | 上传文件/目录 |
| `x` / `Delete` | 删除选中项 |
| `r` / `F5` | 刷新当前目录 |
| `/` | 搜索文件（按文件名过滤） |
| `Esc` | 取消搜索 |
| `g` | 跳转到指定路径 |
| `i` | 查看文件详情 |
| `t` | 查看任务队列 |

### 分页

| 按键 | 功能 |
|------|------|
| `n` / `]` | 下一页 |
| `p` / `[` | 上一页 |

### 其他

| 按键 | 功能 |
|------|------|
| `?` | 显示帮助 |
| `q` / `Ctrl+C` | 退出程序 |

## 🎨 界面预览

```
┌─────────────────────────────────────────────────────────────────────┐
│  CloudHub v0.1  │  账号: aliyun-prod  │  Bucket: my-bucket          │
├─────────────────┬───────────────────────────────────────────────────┤
│ 📁 /            │  Name              Size       Modified            │
│ ├─ 📁 images/   │  ────────────────────────────────────────────     │
│ │  ├─ 📁 2024/  │  📁 avatars/       -          2024-12-20 10:00    │
│ │  └─ 📁 2023/  │  📁 banners/       -          2024-12-19 14:30    │
│ ├─ 📁 docs/     │  📄 logo.png       128 KB     2024-12-18 09:15    │
│ └─ 📁 backup/   │  📄 icon.svg       12 KB      2024-12-17 16:45    │
├─────────────────┴───────────────────────────────────────────────────┤
│ [↑↓] Navigate  [Enter] Open  [d] Download  [u] Upload  [/] Search   │
│ [n/p] Page  [t] Queue  [i] Info  [q] Quit  [?] Help                  │
└─────────────────────────────────────────────────────────────────────┘
```

## 🔌 支持的存储服务

### 阿里云 OSS
- Provider: `oss`
- 需要配置 `endpoint`、`access_key`、`secret_key`
- 示例 endpoint: `oss-cn-hangzhou.aliyuncs.com`

### 腾讯云 COS
- Provider: `cos`
- 需要配置 `endpoint`、`access_key`、`secret_key`
- 示例 endpoint: `cos.ap-guangzhou.myqcloud.com`

### MinIO
- Provider: `minio`
- 需要配置 `endpoint`、`access_key`、`secret_key`
- 可选配置 `use_ssl`（默认 `false`）
- 示例 endpoint: `localhost:9000`

## 📝 使用示例

### 示例 1: 快速上传备份

```bash
# 使用 TUI 模式
cloudhub
# 然后按 'u' 键上传文件

# 或使用命令行
cloudhub upload ./backup.tar.gz -b my-backup-bucket -k backups/2024-12-20.tar.gz
```

### 示例 2: 批量下载文件

```bash
# 在 TUI 中：
# 1. 使用 Space 选择多个文件
# 2. 按 'd' 下载所有选中文件

# 或使用命令行下载目录
cloudhub download images/2024/ -b my-bucket -o ./local/images/
```

### 示例 3: 搜索文件

```bash
# 在 TUI 中：
# 1. 按 '/' 进入搜索模式
# 2. 输入文件名关键词
# 3. 文件列表会自动过滤
```

## 🔧 环境变量

支持通过环境变量覆盖配置（使用 `CLOUDHUB_` 前缀）：

```bash
export CLOUDHUB_SETTINGS_DOWNLOAD_DIR=/tmp/downloads
export CLOUDHUB_SETTINGS_MAX_CONCURRENT=10
export CLOUDHUB_SETTINGS_LOG_LEVEL=debug
```

## 🐛 故障排除

### 配置文件未找到

如果提示配置文件未找到，请确保：
1. 配置文件位于支持的路径之一
2. 文件名正确（`cloudhub.yaml` 或 `.cloudhub.yaml`）
3. 使用 `--config` 参数指定配置文件路径

### 连接失败

检查：
1. `endpoint` 配置是否正确
2. `access_key` 和 `secret_key` 是否有效
3. 网络连接是否正常
4. 防火墙设置是否允许访问

### 权限错误

确保：
1. Access Key 具有相应的 Bucket 访问权限
2. 对于 MinIO，检查用户权限设置

## 📄 License

MIT License

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！
