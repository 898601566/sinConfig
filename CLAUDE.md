# CLAUDE.md

此文件提供 Claude Code (claude.ai/code) 在处理 `sin/config` 模块代码时的指导。

## 项目概述

`sin/config` 是 Sin 框架的统一配置管理模块，基于 Viper 实现，支持多种配置格式、环境变量、配置热重载和完整的验证框架。

### 核心特性

- **多格式支持**: YAML、JSON、TOML、HCL、Java properties 等
- **环境变量**: 支持从环境变量读取配置
- **热重载**: 配置文件修改后自动重载
- **结构体绑定**: 将配置映射到 Go 结构体
- **配置验证**: 支持配置项的类型检查和验证
- **结构体标签验证**: 基于 `validate` 标签的自动验证
- **默认值管理**: 支持通过 `default` 标签设置默认值
- **验证模式**: 灵活的验证规则配置
- **带前缀配置**: 支持配置前缀的便捷方法（适用于模块化配置）
- **MySQL 配置**: 内置 MySQL 数据库配置支持
- **线程安全访问**: 使用读写锁（viperMutex）保护所有配置访问

### 版本历史

| 版本 | 日期 | 主要特性 |
|------|------|----------|
| v1.2 | 2025-01-17 | 带前缀配置 API（GetStringWithPrefix、SetDefaultsWithPrefix） |
| v1.1 | 2025-01-17 | 配置验证框架、结构体标签验证、默认值管理 |
| v1.0 | 2024-01-09 | 基础配置管理、MySQL 配置、配置重置 |

## 目录结构

```
sinConfig/
├── iConfig.go            # Config 接口定义
├── init.go               # 配置初始化功能
├── global.go             # 全局配置访问方法（线程安全）
├── mysql.go              # MySQL 配置实现
├── doc.go                # 包文档
├── validator/            # 验证器包
│   ├── validator.go      # 验证框架核心接口与验证错误定义
│   ├── rules.go          # 内置验证规则
│   ├── struct_validator.go  # 结构体验证器
│   ├── default.go        # 默认值管理器
│   └── validator_test.go # 验证器测试
├── examples/             # 使用示例
│   └── example_validation.go  # 验证功能使用示例
├── iConfig_test.go       # 接口测试
├── init_test.go          # 初始化测试
├── global_test.go        # 全局配置测试
├── mysql_test.go         # MySQL 配置测试
├── concurrency_test.go   # 并发安全测试
├── docs/changes/         # 修改记录文档
├── go.mod                # Go 模块定义
└── README.md             # 项目说明
```

## Go 版本要求

- **Go 版本**: Go 1.19+
- **依赖包**: Viper v1.19.0

## 常用命令

### 构建

```bash
cd sin/config
go build ./...
```

### 测试

```bash
# 运行所有测试
go test -v ./...

# 运行测试并显示覆盖率
go test -v -cover ./...

# 运行特定测试
go test -v -run TestMysqlConfig
go test -v ./validator -run TestValidateStruct

# 运行基准测试
go test -bench=. -benchmem
```

**测试覆盖率**: 83.0%

### 依赖管理

```bash
go mod tidy
go mod verify
```

## 模块架构

### 配置初始化流程

```
┌─────────────────────────────────────────────────────────────┐
│                    配置初始化流程                             │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────┐ │
│  │ Init()   │───▶│ 读取配置  │───▶│ 热重载监听│───▶│ 完成 │ │
│  │          │    │ 文件     │    │ WatchConfig│    │      │ │
│  └──────────┘    └──────────┘    └──────────┘    └──────┘ │
│                                                             │
│  ┌───────────────────────────────────────────────────────┐ │
│  │              线程安全配置访问                           │ │
│  │  SafeGetInt / SafeGetString / SafeGetBool             │ │
│  │  SafeSet / SafeGet / SafeIsSet                        │ │
│  └───────────────────────────────────────────────────────┘ │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### 核心概念

| 概念 | 说明 |
|------|------|
| **Viper** | 配置管理底层库，支持多格式配置 |
| **Config 接口** | 数据库配置接口（GetDSN、GetDatabaseName） |
| **Validator** | 验证框架，支持规则验证和结构体标签验证 |
| **Schema** | 验证模式，定义字段和验证规则的链式 API |
| **Safe API** | 线程安全的配置访问方法 |

## 重要概念

### 基本配置读取

**基础类型获取**：

```go
import "github.com/898601566/sinConfig"

// 获取字符串
host := config.GetString("server.host")

// 获取整数
port := config.GetInt("server.port")

// 获取布尔值
debug := config.GetBool("server.debug")

// 获取浮点数
rate := config.GetFloat64("limit.rate")

// 获取时长
timeout := config.GetDuration("server.timeout")
```

### 线程安全配置访问

**问题背景**：Viper 的 `WatchConfig()` 启用后，多个 goroutine 同时访问配置会导致 "concurrent map read and map write" panic

**解决方案**：使用 `viperMutex` 读写锁（sync.RWMutex）保护所有配置访问

| 函数 | 说明 | 示例 |
|------|------|------|
| `GetInt(key string) int` | 线程安全获取整数 | `GetInt("maxErrNum")` |
| `GetString(key string) string` | 线程安全获取字符串 | `GetString("server.host")` |
| `GetBool(key string) bool` | 线程安全获取布尔值 | `GetBool("cache.enabled")` |
| `GetFloat64(key string) float64` | 线程安全获取浮点数 | `GetFloat64("rsi.upperThreshold")` |
| `Set(key string, value any)` | 线程安全设置配置值 | `Set("maxErrNum", 3)` |
| `Get(key string) any` | 线程安全获取配置值 | `Get("server.port")` |
| `GetStringSlice(key string) []string` | 线程安全获取字符串数组 | `GetStringSlice("platform")` |
| `IsSet(key string) bool` | 线程安全检查配置是否存在 | `IsSet("database.mysql")` |

**实现细节**：
- 所有 `Get*` 函数内部使用 `viperMutex.RLock()` 保护（读锁，可并发）
- `Set()` 函数使用 `viperMutex.Lock()` 保护（写锁，独占）
- 默认值设置使用 `defaultConfigMutex` 保护（viper.SetDefault 非线程安全）

### 带前缀的配置获取

**适用场景**：模块化配置、指标参数、插件配置等需要统一前缀的场景

| 函数 | 说明 | 示例 |
|------|------|------|
| `GetStringWithPrefix(prefix, key, defaultValue) string` | 获取带前缀的字符串配置 | `GetStringWithPrefix("macd", "period", "26")` |
| `GetIntWithPrefix(prefix, key, defaultValue) int` | 获取带前缀的整数配置 | `GetIntWithPrefix("rsi", "period", 14)` |
| `GetBoolWithPrefix(prefix, key, defaultValue) bool` | 获取带前缀的布尔配置 | `GetBoolWithPrefix("macd", "isActive", false)` |
| `GetFloat64WithPrefix(prefix, key, defaultValue) float64` | 获取带前缀的浮点数配置 | `GetFloat64WithPrefix("rsi", "threshold", 70.0)` |
| `SetDefaultsWithPrefix(prefix, defaults) error` | 批量设置带前缀的默认值 | `SetDefaultsWithPrefix("macd", defaults)` |

**实现说明**：
- `GetIntWithPrefix` 和 `GetFloat64WithPrefix` 使用泛型内部实现 `getWithPrefix[T comparable]`
- `GetStringWithPrefix` 和 `GetBoolWithPrefix` 保持特殊逻辑（空值检查和 IsSet 检查）
- 内部泛型实现减少了代码重复，提高了可维护性

**使用示例**：

```go
// 配置文件 (config.yaml)
// macd:
//   fastPeriod: 12
//   slowPeriod: 26
//   signalPeriod: 9
//   isActive: true

// 读取单个配置
fastPeriod := config.GetIntWithPrefix("macd", "fastPeriod", 12)
isActive := config.GetBoolWithPrefix("macd", "isActive", false)

// 批量设置默认值
defaults := map[string]any{
    "fastPeriod": 12,
    "slowPeriod": 26,
    "signalPeriod": 9,
    "isActive": true,
}
config.SetDefaultsWithPrefix("macd", defaults)
```

### MySQL 配置

**MysqlConfig 结构体**：

```go
type MysqlConfig struct {
    Host         string // 主机地址
    Port         string // 端口
    Username     string // 用户名
    Password     string // 密码
    DatabaseName string // 数据库名
    Charset      string // 字符集（默认 utf8mb4）
    Parsetime    string // 时间解析（默认 True）
    Timeout      string // 连接超时
    ReadTimeout  string // 读超时
    WriteTimeout string // 写超时
}
```

**使用方式**：

```go
import "github.com/898601566/sinConfig"

// 方式 1: 从配置文件加载
var mysqlConfig config.MysqlConfig
config.UnmarshalKey("database.mysql", &mysqlConfig)

// 方式 2: 使用默认配置
mysqlConfig := config.DefaultMysqlConfig()
mysqlConfig.Password = "mypassword"
mysqlConfig.DatabaseName = "mydb"

// 验证配置
if err := mysqlConfig.Validate(); err != nil {
    log.Fatal(err)
}

// 获取 DSN
dsn := mysqlConfig.GetDSN()
// 输出: root:password@tcp(localhost:3306)/mydb?charset=utf8mb4&parseTime=True&loc=Local
```

### 配置验证

**方式一：使用验证模式**

```go
import (
    "github.com/898601566/sinConfig"
    "github.com/898601566/sinConfig/validator"
)

func validateConfiguration() error {
    // 创建验证模式
    schema := validator.NewSchema().
        Field("server.port", true, &validator.Range{Min: 1, Max: 65535}).
        Field("server.host", true, &validator.Required{}).
        Field("database.mysql.username", true, &validator.Required{}).
        Field("database.mysql.database_name", true, &validator.Required{}).
        Field("app.env", true, &validator.Enum{Values: []any{"dev", "test", "prod"}})

    // 验证配置
    return config.ValidateConfig(schema)
}
```

**方式二：使用结构体标签验证**

```go
type ServerConfig struct {
    Port    int    `validate:"required,min=1,max=65535" mapstructure:"port"`
    Host    string `validate:"required,url" mapstructure:"host"`
    Timeout string `validate:"min=1" mapstructure:"timeout"`
    Debug   bool   `mapstructure:"debug"`
}

var serverConfig ServerConfig
config.UnmarshalKey("server", &serverConfig)

// 验证配置
if err := config.ValidateStruct(&serverConfig); err != nil {
    log.Fatalf("配置验证失败: %v", err)
}
```

**支持的验证规则**：

| 规则 | 参数 | 说明 | 示例 |
|------|------|------|------|
| `required` | 无 | 字段不能为空 | `validate:"required"` |
| `min` | 数值 | 数值/字符串最小值 | `validate:"min=1"` |
| `max` | 数值 | 数值/字符串最大值 | `validate:"max=100"` |
| `range` | min,max | 数值范围 | `validate:"range=1,65535"` |
| `email` | 无 | 验证邮箱格式 | `validate:"email"` |
| `url` | 无 | 验证 URL 格式 | `validate:"url"` |
| `enum` | 值列表 | 枚举值验证 | `validate:"enum=dev,test,prod"` |
| `regexp` | 正则:消息 | 正则表达式验证 | `validate:"regexp=^[a-z]+$:只能包含小写字母"` |

### 默认值管理

**使用 default 标签**：

```go
type AppConfig struct {
    Port    int           `default:"8080" mapstructure:"port"`
    Host    string        `default:"localhost" mapstructure:"host"`
    Timeout time.Duration `default:"30s" mapstructure:"timeout"`
    Debug   bool          `default:"false" mapstructure:"debug"`
}

var appConfig AppConfig
config.UnmarshalKey("app", &appConfig)

// 应用默认值
if err := config.ApplyDefaults(&appConfig); err != nil {
    log.Fatal(err)
}
```

## 初始化方式

### 默认初始化

```go
// 读取当前目录的 config.yaml
if err := config.Init(); err != nil {
    log.Fatal(err)
}
```

### 自定义配置文件名

```go
// 读取 app.yaml
if err := config.InitWithConfigName("app"); err != nil {
    log.Fatal(err)
}
```

### 完整路径初始化

```go
// 指定完整路径
if err := config.InitWithPath("/etc/myapp/config.yaml"); err != nil {
    log.Fatal(err)
}
```

### 使用选项初始化

```go
// 使用选项模式灵活配置
if err := config.InitWithOptions(
    config.WithConfigName("config"),
    config.WithConfigPaths(".", "/etc/myapp", "./config"),
    config.WithEnvPrefix("APP"),
    config.WithAutomaticEnv(),
); err != nil {
    log.Fatal(err)
}
```

## 配置文件格式

### YAML 格式（推荐）

```yaml
# config.yaml
app:
  name: "Sin Application"
  version: "1.0.0"
  env: "production"

server:
  port: 8080
  host: "0.0.0.0"
  debug: true
  timeout: 30s

database:
  mysql:
    host: localhost
    port: "3306"
    username: root
    password: password
    database_name: mydb
    charset: utf8mb4

cluster:
  servers:
    - server1.example.com
    - server2.example.com
  ports:
    - 8080
    - 8081
    - 8082

schedule:
  start: 2024-01-01T00:00:00Z
```

## 开发注意事项

### 添加新功能

1. **配置相关功能**：
   - 在 `global.go` 中添加新的获取函数
   - 添加线程安全的 Safe* 版本
   - 添加充分的单元测试

2. **验证相关功能**：
   - 在 `validator/` 目录添加新的验证规则
   - 实现 `Rule` 接口
   - 添加验证规则测试

3. **配置初始化**：
   - 在 `init.go` 中添加新的选项
   - 实现 `Option` 函数类型
   - 更新初始化文档

### 代码风格

- **命名约定**：驼峰命名，缩写词大写（`HTTP`、`URL`、`DSN`）
- **注释规范**：使用中文注释，说明用途、参数和返回值
- **错误处理**：始终处理错误，使用 `fmt.Errorf` 包装
- **并发安全**：使用 `sync.RWMutex` 保护共享状态

## 代码注释规范

### 注释模板

```go
// 结构体注释：简要说明 + 关键设计
// MysqlConfig MySQL 数据库配置结构体
type MysqlConfig struct {
    Host         string // 主机地址
    Port         string // 端口
    ...
}

// 函数注释：功能说明 + 业务流程（如果复杂）
// SafeGetInt 线程安全获取整数配置值
// 使用读写锁保护并发访问
func SafeGetInt(key string) int { ... }

// Validate 验证配置
// 流程：检查必需字段 -> 设置默认值 -> 应用验证规则
func (s *Schema) Validate(cfg map[string]any) error { ... }
```

### 注释原则

1. **精简冗余注释**：移除显而易见的参数说明、冗余的示例代码
2. **补齐业务流程**：为核心业务流程添加清晰的步骤说明
3. **保持关键注释**：保留复杂算法和关键逻辑的注释

### 示例对比

```go
// ❌ 冗余注释
// NewDefaults 创建默认值管理器
//
// 返回：
//
//	*Defaults: 新的默认值管理器实例
//
// 示例：
//
//	defaults := validator.NewDefaults()
func NewDefaults() *Defaults { ... }

// ✅ 精简注释
// NewDefaults 创建默认值管理器
func NewDefaults() *Defaults { ... }
```

```go
// ❌ 冗余注释
// Validate 验证配置
//
// 参数：
//
//	cfg: 配置 map（通常是 viper.AllSettings() 的返回值）
//
// 返回：
//
//	error: 验证失败时返回错误，成功时返回 nil
//
// 验证逻辑：
//  1. 检查必需字段是否存在
//  2. 为不存在的字段设置默认值
//  3. 应用所有验证规则
func (s *Schema) Validate(cfg map[string]any) error { ... }

// ✅ 精简 + 业务流程注释
// Validate 验证配置
// 流程：检查必需字段 -> 设置默认值 -> 应用验证规则
func (s *Schema) Validate(cfg map[string]any) error { ... }
```

### 线程安全注意事项

**Viper 并发问题**：
- Viper 内部使用 map，当使用 `WatchConfig()` 时，多个 goroutine 同时读写会导致 panic
- 使用 `viperMutex` 读写锁保护所有配置访问
- 使用 `defaultConfigMutex` 互斥锁保护默认值设置（viper.SetDefault 非线程安全）

**读写锁优化**：
- 读操作使用 `RLock()`：多个读操作可以并发
- 写操作使用 `Lock()`：写操作独占

```go
// 读操作（可并发）
func GetInt(key string) int {
    viperMutex.RLock()
    defer viperMutex.RUnlock()
    return viper.GetInt(key)
}

// 写操作（独占）
func Set(key string, value any) {
    viperMutex.Lock()
    defer viperMutex.Unlock()
    viper.Set(key, value)
}
```

## 测试策略

### 单元测试

```go
func TestGetString(t *testing.T) {
    // 设置测试配置
    config.Set("test.key", "value")

    // 测试获取
    result := config.GetString("test.key")
    if result != "value" {
        t.Errorf("期望 'value'，得到 '%s'", result)
    }
}
```

### 表驱动测试

```go
func TestGetIntWithPrefix(t *testing.T) {
    tests := []struct {
        name         string
        prefix       string
        key          string
        defaultValue int
        setup        func()
        want         int
    }{
        {
            name:         "配置存在",
            prefix:       "macd",
            key:          "period",
            defaultValue: 26,
            setup: func() {
                config.Set("macd.period", 12)
            },
            want: 12,
        },
        {
            name:         "配置不存在，使用默认值",
            prefix:       "rsi",
            key:          "period",
            defaultValue: 14,
            setup:        func() {},
            want:         14,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            tt.setup()
            if got := config.GetIntWithPrefix(tt.prefix, tt.key, tt.defaultValue); got != tt.want {
                t.Errorf("GetIntWithPrefix() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### 并发测试

```go
func TestGetInt_Concurrent(t *testing.T) {
    config.Set("test.key", 100)
    var wg sync.WaitGroup

    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            config.GetInt("test.key")
        }()
    }

    wg.Wait()
}
```

## 依赖管理

### 主要依赖

| 依赖包 | 版本 | 用途 |
|-------|------|------|
| `github.com/spf13/viper` | v1.19.0 | 配置管理核心库 |
| `github.com/fsnotify/fsnotify` | v1.7.0 | 文件系统监控 |

### 添加新依赖

```bash
go get github.com/new/package@latest
go mod tidy
```

## 常见问题排查

### 配置文件未找到

**问题**: `Config File "config" Not Found`

**解决**:
- 检查配置文件路径是否正确
- 使用 `AddConfigPath()` 添加搜索路径
- 使用 `InitWithPath()` 指定完整路径

### 并发访问 panic

**问题**: `concurrent map read and map write`

**解决**:
- 所有 `Get*` 和 `Set*` 函数都已内置线程安全保护
- 直接使用即可，无需额外处理
- 禁用 `WatchConfig()`（如果不需要热重载）

### 配置验证失败

**问题**: 结构体验证返回错误

**解决**:
- 检查 `validate` 标签格式是否正确
- 使用 `ApplyDefaults()` 先应用默认值
- 查看详细的验证错误信息

### 默认值不生效

**问题**: `default` 标签设置的默认值未生效

**解决**:
- 确保调用了 `ApplyDefaults()`
- 检查 `default` 标签的值类型是否匹配
- 默认值只在配置不存在时生效

## 修改文档

**重要**：每次修改代码后，必须在 `docs/changes/` 目录下创建修改记录文档：

```
docs/changes/
└── YYYY-MM-DD-修改描述.md
```

文档模板：

```markdown
# 修改描述 - YYYY-MM-DD

## 修改概述
简要说明本次修改的目的和内容

## 修改文件
- `path/to/file.go` - 修改说明

## 技术细节
详细描述修改的技术细节、理由和影响

## 测试说明
如何测试这些修改
```

**最近的重要修改**：
- **2025-01-31**: 优化带前缀配置获取函数，使用泛型减少代码重复
- **2025-01-17**: 新增配置验证框架和结构体标签验证
- **2024-01-09**: 添加线程安全保护，使用 `viperMutex` 读写锁

## 最佳实践

### 1. 配置验证

始终在应用启动时验证配置的有效性：

```go
func main() {
    if err := config.Init(); err != nil {
        log.Fatal(err)
    }

    // 验证配置
    if err := validateConfig(); err != nil {
        log.Fatalf("配置验证失败: %v", err)
    }

    // 启动应用
    startApplication()
}
```

### 2. 使用结构体标签验证

为所有配置结构体添加验证规则：

```go
type ServerConfig struct {
    Port    int    `validate:"required,min=1,max=65535" mapstructure:"port"`
    Host    string `validate:"required" mapstructure:"host"`
    Timeout string `validate:"required,min=1s" mapstructure:"timeout"`
}
```

### 3. 设置合理的默认值

使用 `default` 标签为可选字段设置默认值：

```go
type AppConfig struct {
    Name string `validate:"required" mapstructure:"name"`
    Port int    `validate:"min=1,max=65535" default:"8080" mapstructure:"port"`
}
```

### 4. 多环境配置

```
project/
├── config/
│   ├── config.yaml         # 基础配置
│   ├── config.dev.yaml     # 开发环境
│   └── config.prod.yaml    # 生产环境
```

### 5. 敏感信息处理

```yaml
# ❌ 不推荐：直接在配置文件中存储密码
database:
  password: "mypassword"

# ✅ 推荐：使用环境变量
# 在代码中配置:
config.BindEnv("database.password", "DB_PASSWORD")

# 设置环境变量:
# export DB_PASSWORD=mypassword
```

## 相关资源

- [README.md](./README.md) - 项目说明和快速开始指南
- [validator/validator.go](./validator/validator.go) - 验证框架接口定义
- [examples/example_validation.go](./examples/example_validation.go) - 验证功能示例
