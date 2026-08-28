# Config - 配置管理模块

Config 是 Sin 框架的统一配置管理模块，基于 Viper 实现，支持多种配置格式、环境变量、配置热重载和完整的验证框架。

## 功能特性

- ✅ **多格式支持**: YAML、JSON、TOML、HCL、Java properties 等
- ✅ **环境变量**: 支持从环境变量读取配置
- ✅ **热重载**: 配置文件修改后自动重载
- ✅ **结构体绑定**: 将配置映射到 Go 结构体
- ✅ **配置验证**: 支持配置项的类型检查和验证
- ✅ **结构体标签验证**: 基于 `validate` 标签的自动验证
- ✅ **默认值管理**: 支持通过 `default` 标签设置默认值
- ✅ **验证模式**: 灵活的验证规则配置
- ✅ **带前缀配置**: 支持配置前缀的便捷方法（适用于模块化配置）
- ✅ **MySQL 配置**: 内置 MySQL 数据库配置支持
- ✅ **完整测试**: 83%+ 代码覆盖率
- ✅ **线程安全**: 所有配置访问函数内置读写锁保护

## 安装

```bash
go get github.com/898601566/sinConfig
```

## 依赖

```go
require (
    github.com/spf13/viper v1.19.0
    github.com/fsnotify/fsnotify v1.7.0
)
```

## 线程安全说明

本模块的所有配置访问函数都已内置线程安全保护：

- **读操作**（`GetInt`、`GetString` 等）：使用 `viperMutex.RLock()` 读写锁的读锁，允许多个 goroutine 并发读取
- **写操作**（`Set`）：使用 `viperMutex.Lock()` 读写锁的写锁，独占访问
- **默认值设置**：使用 `defaultConfigMutex.Mutex` 互斥锁保护（viper.SetDefault 非线程安全）

**实现原理**：

```go
// 读操作示例（可并发）
func GetInt(key string) int {
    viperMutex.RLock()
    defer viperMutex.RUnlock()
    return viper.GetInt(key)
}

// 写操作示例（独占）
func Set(key string, value any) {
    viperMutex.Lock()
    defer viperMutex.Unlock()
    viper.Set(key, value)
}
```

**为什么需要线程安全**：

Viper 的 `WatchConfig()` 启用后，配置文件变更监听会在后台 goroutine 中运行，此时多个 goroutine 同时访问配置会导致 "concurrent map read and map write" panic。本模块通过读写锁解决了这个问题。

## 快速开始

### 1. 基本使用

创建配置文件 `config.yaml`:

```yaml
server:
  port: 8080
  host: localhost
  debug: true

database:
  mysql:
    host: localhost
    port: "3306"
    username: root
    password: password
    database_name: mydb
    charset: utf8mb4
```

在代码中使用（所有函数都是线程安全的）：

```go
package main

import (
    "github.com/898601566/sinConfig"
    "log"
)

func main() {
    // 初始化配置（默认读取 config.yaml）
    if err := config.Init(); err != nil {
        log.Fatalf("配置初始化失败: %v", err)
    }

    // 读取配置
    port := config.GetInt("server.port")
    host := config.GetString("server.host")
    debug := config.GetBool("server.debug")

    log.Printf("服务器: %s:%d", host, port)
}
```

### 2. MySQL 配置

```go
package main

import (
    "github.com/898601566/sinConfig"
    "database/sql"
    "log"
    _ "github.com/go-sql-driver/mysql"
)

func main() {
    // 初始化配置
    if err := config.Init(); err != nil {
        log.Fatal(err)
    }

    // 从配置文件加载 MySQL 配置
    var mysqlConfig config.MysqlConfig
    if err := config.UnmarshalKey("database.mysql", &mysqlConfig); err != nil {
        log.Fatal(err)
    }

    // 验证配置
    if err := mysqlConfig.Validate(); err != nil {
        log.Fatalf("MySQL 配置无效: %v", err)
    }

    // 获取 DSN 并连接数据库
    dsn := mysqlConfig.GetDSN()
    db, err := sql.Open("mysql", dsn)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    log.Printf("连接到数据库: %s", mysqlConfig.GetDatabaseName())
}
```

### 3. 结构体绑定

```go
package main

import (
    "github.com/898601566/sinConfig"
    "log"
)

type ServerConfig struct {
    Port int    `mapstructure:"port"`
    Host string `mapstructure:"host"`
    Debug bool  `mapstructure:"debug"`
}

type AppConfig struct {
    Server ServerConfig `mapstructure:"server"`
    Name   string       `mapstructure:"name"`
}

func main() {
    if err := config.Init(); err != nil {
        log.Fatal(err)
    }

    // 绑定配置到结构体
    var appConfig AppConfig
    if err := config.Unmarshal(&appConfig); err != nil {
        log.Fatal(err)
    }

    log.Printf("应用: %s", appConfig.Name)
    log.Printf("端口: %d", appConfig.Server.Port)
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

## 配置读取 API

### 基础类型

| 函数 | 说明 | 示例 |
|------|------|------|
| `GetString(key string) string` | 获取字符串配置 | `GetString("server.host")` → `"localhost"` |
| `GetInt(key string) int` | 获取整数配置 | `GetInt("server.port")` → `8080` |
| `GetInt64(key string) int64` | 获取 int64 配置 | `GetInt64("app.id")` → `123456789` |
| `GetBool(key string) bool` | 获取布尔配置 | `GetBool("server.debug")` → `true` |
| `GetFloat64(key string) float64` | 获取浮点数配置 | `GetFloat64("limit.rate")` → `3.14` |
| `GetTime(key string) time.Time` | 获取时间配置 | `GetTime("schedule.start")` → `2024-01-01` |
| `GetDuration(key string) time.Duration` | 获取时长配置 | `GetDuration("timeout")` → `30s` |

### 复杂类型

| 函数 | 说明 | 示例 |
|------|------|------|
| `GetStringSlice(key string) []string` | 获取字符串数组 | `GetStringSlice("servers")` → `["s1", "s2"]` |
| `GetIntSlice(key string) []int` | 获取整数数组 | `GetIntSlice("ports")` → `[8080, 8081]` |
| `GetStringMap(key string) map[string]any` | 获取 Map | `GetStringMap("metadata")` → `map[env:production]` |
| `GetStringMapString(key string) map[string]string` | 获取字符串 Map | `GetStringMapString("labels")` → `map[app:myapp]` |

### 配置操作

| 函数 | 说明 |
|------|------|
| `Set(key string, value any)` | 设置配置值 |
| `IsSet(key string) bool` | 检查配置是否存在 |
| `AllKeys() []string` | 获取所有配置键 |
| `AllSettings() map[string]any` | 获取所有配置 |

### 环境变量

| 函数 | 说明 | 示例 |
|------|------|------|
| `SetEnvPrefix(prefix string)` | 设置环境变量前缀 | `SetEnvPrefix("APP")` |
| `AutomaticEnv()` | 自动绑定环境变量 | 配合前缀使用 |
| `BindEnv(key string, envkeys ...string) error` | 绑定配置键到环境变量 | `BindEnv("password", "DB_PASSWORD")` |

### 带前缀的配置获取

| 函数 | 说明 | 示例 |
|------|------|------|
| `GetStringWithPrefix(prefix, key, defaultValue) string` | 获取带前缀的字符串配置 | `GetStringWithPrefix("macd", "period", "26")` → `"12"` |
| `GetIntWithPrefix(prefix, key, defaultValue) int` | 获取带前缀的整数配置 | `GetIntWithPrefix("rsi", "period", 14)` → `14` |
| `GetBoolWithPrefix(prefix, key, defaultValue) bool` | 获取带前缀的布尔配置 | `GetBoolWithPrefix("macd", "isActive", false)` → `true` |
| `GetFloat64WithPrefix(prefix, key, defaultValue) float64` | 获取带前缀的浮点数配置 | `GetFloat64WithPrefix("rsi", "threshold", 70.0)` → `70.0` |
| `SetDefaultsWithPrefix(prefix, defaults) error` | 批量设置带前缀的默认值 | `SetDefaultsWithPrefix("macd", defaults)` |

**实现说明**：
- `GetIntWithPrefix` 和 `GetFloat64WithPrefix` 使用泛型内部实现 `getWithPrefix[T comparable]`
- `GetStringWithPrefix` 和 `GetBoolWithPrefix` 保持特殊逻辑（空值检查和 IsSet 检查）
- 内部泛型实现减少了代码重复，提高了可维护性

**使用场景**：适用于模块化配置、指标参数、插件配置等需要统一前缀的场景。

**示例**：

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

## MySQL 配置

### MysqlConfig 结构体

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

### 配置文件示例

```yaml
database:
  mysql:
    host: localhost
    port: "3306"
    username: root
    password: password
    database_name: mydb
    charset: utf8mb4
    parsetime: "True"
    timeout: 10s
    read_timeout: 30s
    write_timeout: 30s
```

### 使用方法

```go
// 方式 1: 从配置文件加载
var mysqlConfig config.MysqlConfig
config.UnmarshalKey("database.mysql", &mysqlConfig)

// 方式 2: 使用默认配置
mysqlConfig := config.DefaultMysqlConfig()
mysqlConfig.Password = "mypassword"
mysqlConfig.DatabaseName = "mydb"

// 方式 3: 手动创建
mysqlConfig := &config.MysqlConfig{
    Host:         "localhost",
    Port:         "3306",
    Username:     "root",
    Password:     "password",
    DatabaseName: "mydb",
    Charset:      "utf8mb4",
    Parsetime:    "True",
}

// 验证配置
if err := mysqlConfig.Validate(); err != nil {
    log.Fatal(err)
}

// 获取 DSN
dsn := mysqlConfig.GetDSN()
// 输出: root:password@tcp(localhost:3306)/mydb?charset=utf8mb4&parseTime=True&loc=Local

// 获取连接 URL（另一种格式）
url := mysqlConfig.GetConnectionURL()
// 输出: mysql://root:password@localhost:3306/mydb?charset=utf8mb4&parseTime=True

// 获取数据库名
dbName := mysqlConfig.GetDatabaseName()
```

## 配置验证

### 结构体标签验证

使用 `validate` 标签对结构体字段进行自动验证：

```go
package main

import (
    "github.com/898601566/sinConfig"
    "log"
)

type ServerConfig struct {
    Port    int    `validate:"required,min=1,max=65535" mapstructure:"port"`
    Host    string `validate:"required,url" mapstructure:"host"`
    Timeout string `validate:"min=1" mapstructure:"timeout"`
    Debug   bool   `mapstructure:"debug"`
}

func main() {
    if err := config.Init(); err != nil {
        log.Fatal(err)
    }

    var serverConfig ServerConfig
    if err := config.UnmarshalKey("server", &serverConfig); err != nil {
        log.Fatal(err)
    }

    // 验证配置
    if err := config.ValidateStruct(&serverConfig); err != nil {
        log.Fatalf("配置验证失败: %v", err)
    }

    log.Printf("配置验证通过: %+v", serverConfig)
}
```

### 支持的验证规则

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

### 默认值设置

使用 `default` 标签为字段设置默认值：

```go
type AppConfig struct {
    Port    int           `default:"8080" mapstructure:"port"`
    Host    string        `default:"localhost" mapstructure:"host"`
    Timeout time.Duration `default:"30s" mapstructure:"timeout"`
    Debug   bool          `default:"false" mapstructure:"debug"`
}

var appConfig AppConfig
if err := config.UnmarshalKey("app", &appConfig); err != nil {
    log.Fatal(err)
}

// 应用默认值
if err := config.ApplyDefaults(&appConfig); err != nil {
    log.Fatalf("应用默认值失败: %v", err)
}

log.Printf("配置: %+v", appConfig)
```

### 验证模式验证

使用验证模式对配置进行灵活的验证：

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
    if err := config.ValidateConfig(schema); err != nil {
        return err
    }

    return nil
}
```

### 验证并设置默认值

一次性完成验证和默认值设置：

```go
type Config struct {
    Port    int    `validate:"min=1,max=65535" default:"8080"`
    Host    string `validate:"required,url" default:"http://localhost"`
    Debug   bool   `default:"false"`
}

var cfg Config
if err := config.UnmarshalKey("app", &cfg); err != nil {
    log.Fatal(err)
}

// 先应用默认值
if err := config.ApplyDefaults(&cfg); err != nil {
    log.Fatal(err)
}

// 再验证配置
if err := config.ValidateStruct(&cfg); err != nil {
    log.Fatalf("配置验证失败: %v", err)
}
```

### 自定义验证规则

实现 `validator.Rule` 接口创建自定义规则：

```go
package validator

import (
    "errors"
    "strings"
)

// CustomRule 自定义验证规则
type CustomRule struct {
    AllowedValues []string
}

func (r *CustomRule) Validate(key string, value any) error {
    str, ok := value.(string)
    if !ok {
        return &ValidationError{Field: key, Msg: "必须是字符串类型"}
    }

    for _, allowed := range r.AllowedValues {
        if strings.EqualFold(str, allowed) {
            return nil
        }
    }

    return &ValidationError{
        Field: key,
        Msg:   fmt.Sprintf("值必须是以下之一: %v", r.AllowedValues),
    }
}

func (r *CustomRule) Message() string {
    return "自定义验证规则"
}
```

### 验证错误处理

验证错误包含详细的字段和错误信息：

```go
err := config.ValidateStruct(&config)
if err != nil {
    if validationErr, ok := err.(*validator.ValidationError); ok {
        log.Printf("验证失败 - 字段: %s, 错误: %s",
            validationErr.Field, validationErr.Msg)
    }
    return err
}
```

## Config 接口

```go
// Config 数据库配置接口
type Config interface {
    GetDSN() string           // 获取数据源名称
    GetDatabaseName() string  // 获取数据库名称
}

// MysqlConfig 实现了 Config 接口
var _ Config = (*MysqlConfig)(nil)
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
  rate: 3.14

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

## 文件结构

```
sinConfig/
├── iConfig.go            # Config 接口定义
├── init.go               # 配置初始化功能
├── global.go             # 全局配置访问方法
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
└── README.md             # 本文档
```

## 高级用法

### 环境变量配置

```go
// 设置环境变量前缀
config.SetEnvPrefix("APP")
config.AutomaticEnv()

// 环境变量: APP_SERVER_PORT=9090
// 读取方式:
port := config.GetInt("server.port")  // 从环境变量读取 9090
```

### 配置热重载

```go
// 配置文件变更时自动重新加载
config.WatchConfig()

// 设置配置变更回调
config.OnConfigChange(func(e fsnotify.Event) {
    log.Printf("配置文件已修改: %s", e.Name)
    // 重新初始化服务、更新缓存等
})
```

### 配置路径管理

```go
// 添加配置搜索路径
config.AddConfigPath("/etc/myapp")
config.AddConfigPath("./config")
config.AddConfigPath(".")

// 获取当前配置路径
paths := config.GetConfigPaths()
log.Printf("配置搜索路径: %v", paths)

// 重置配置路径
config.ResetConfigPaths()

// 使用自定义路径初始化
config.InitWithOptions(
    config.WithConfigPaths("/custom/path"),
)
```

### 配置重置（测试用）

```go
// 重置所有配置状态（主要用于测试）
config.Reset()

// 重新初始化
config.Init()
```

### 从 Map 加载配置

```go
configMap := map[string]any{
    "server": map[string]any{
        "port": 8080,
        "host": "localhost",
    },
    "app": map[string]any{
        "name": "MyApp",
    },
}

config.LoadConfigFromMap(configMap)
```

### 从环境变量加载配置

```go
// 适用于容器化部署
config.LoadConfigFromEnv("APP")

// 配合自动绑定使用
config.SetEnvPrefix("APP")
config.AutomaticEnv()
```

## 测试

运行测试:

```bash
# 运行所有测试
go test -v

# 运行测试并显示覆盖率
go test -v -cover

# 运行特定测试
go test -v -run TestMysqlConfig

# 运行基准测试
go test -bench=. -benchmem
```

测试覆盖率: **83.0%**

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

## 代码贡献

欢迎为 sin/config 项目贡献代码！在提交 PR 之前，请确保遵循以下规范：

### 开发流程

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 提交 Pull Request

### 代码规范

- 遵循 Go 代码风格指南
- 为公共 API 添加中文注释
- 为新功能添加单元测试
- 确保所有测试通过 (`go test -v ./...`)
- 测试覆盖率不低于 80%

### 提交信息规范

提交信息格式：

```
<type>: <subject>

<body>

<footer>
```

Type 类型：
- `feat`: 新功能
- `fix`: 修复 Bug
- `docs`: 文档更新
- `style`: 代码格式调整
- `refactor`: 代码重构
- `test`: 测试相关
- `chore`: 构建/工具链相关

示例：

```
feat: 添加带前缀的配置获取方法

- 新增 GetIntWithPrefix 方法
- 新增 GetStringWithPrefix 方法
- 新增 SetDefaultsWithPrefix 方法

Closes #123
```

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

func validateConfig() error {
    // 使用验证模式验证关键配置
    schema := validator.NewSchema().
        Field("server.port", true, &validator.Range{Min: 1, Max: 65535}).
        Field("server.host", true, &validator.Required{}).
        Field("database.mysql.username", true, &validator.Required{})

    return config.ValidateConfig(schema)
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

// 使用时自动验证
var cfg ServerConfig
if err := config.UnmarshalKey("server", &cfg); err != nil {
    return err
}

if err := config.ValidateStruct(&cfg); err != nil {
    return err
}
```

### 3. 设置合理的默认值

使用 `default` 标签为可选字段设置默认值：

```go
type AppConfig struct {
    // 必需字段
    Name string `validate:"required" mapstructure:"name"`

    // 可选字段，有默认值
    Port    int           `validate:"min=1,max=65535" default:"8080" mapstructure:"port"`
    Host    string        `default:"localhost" mapstructure:"host"`
    Timeout time.Duration `default:"30s" mapstructure:"timeout"`
    Debug   bool          `default:"false" mapstructure:"debug"`
}
```

### 4. 配置文件组织

```
project/
├── config/
│   ├── config.yaml         # 基础配置
│   ├── config.dev.yaml     # 开发环境
│   └── config.prod.yaml    # 生产环境
├── main.go
└── go.mod
```

### 2. 敏感信息处理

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

### 3. 配置验证

```go
func validateConfig() error {
    // 检查必需的配置项
    required := []string{"server.port", "database.host"}
    for _, key := range required {
        if !config.IsSet(key) {
            return fmt.Errorf("缺少必需的配置: %s", key)
        }
    }

    // 验证端口范围
    port := config.GetInt("server.port")
    if port < 1 || port > 65535 {
        return fmt.Errorf("端口号无效: %d", port)
    }

    // 验证 MySQL 配置
    var mysqlConfig config.MysqlConfig
    if err := config.UnmarshalKey("database.mysql", &mysqlConfig); err != nil {
        return err
    }
    if err := mysqlConfig.Validate(); err != nil {
        return err
    }

    return nil
}
```

### 4. 使用默认值

```go
// 使用 DefaultMysqlConfig 获取默认配置
mysqlConfig := config.DefaultMysqlConfig()
mysqlConfig.Host = "localhost"
mysqlConfig.Password = os.Getenv("DB_PASSWORD")
mysqlConfig.DatabaseName = "mydb"
```

### 5. 配置优先级

Viper 的配置优先级（从高到低）:

1. 显式调用 `Set()` 设置的值
2. 命令行参数
3. 环境变量
4. 配置文件
5. 默认值

## 注意事项

1. **配置文件路径**: 默认在当前目录查找 `config.yaml`，可通过 `AddConfigPath()` 添加搜索路径
2. **配置热重载**: 生产环境谨慎使用，避免配置不一致导致问题
3. **敏感信息**: 不要将密码等敏感信息提交到版本控制
4. **配置验证**: 启动时验证配置的有效性
5. **线程安全**: 所有配置访问函数都已内置读写锁保护，无需额外处理

## 版本历史

- **v1.2.1** (2025-01-31)
  - ⚡ 优化带前缀配置获取函数，使用泛型减少代码重复
  - ⚡ `GetIntWithPrefix` 和 `GetFloat64WithPrefix` 现在使用泛型内部实现
  - 🗑️ 移除 `type_checker.go`（功能与 Viper 重复）
  - 📝 更新文档

- **v1.2.0** (2025-01-17)
  - ✨ 新增带前缀的配置获取方法
  - ✨ `GetStringWithPrefix()` - 获取带前缀的字符串配置
  - ✨ `GetIntWithPrefix()` - 获取带前缀的整数配置
  - ✨ `GetBoolWithPrefix()` - 获取带前缀的布尔配置
  - ✨ `GetFloat64WithPrefix()` - 获取带前缀的浮点数配置
  - ✨ `SetDefaultsWithPrefix()` - 批量设置带前缀的默认值
  - 🔄 从 sinBitCoin/core/base.go 迁移配置方法到统一 API
  - 📝 更新文档，添加带前缀配置说明

- **v1.1.0** (2025-01-17)
  - ✨ 新增配置验证框架
  - ✨ 支持结构体标签验证（`validate` 标签）
  - ✨ 支持默认值管理（`default` 标签）
  - ✨ 内置 8 种验证规则（required, min, max, range, email, url, enum, regexp）
  - ✨ 验证模式 API（Schema）
  - ✨ 类型检查器
  - ✨ 完整的验证器单元测试
  - 📝 更新文档，添加验证功能说明

- **v1.0.0** (2024-01-09)
  - 重构代码结构，添加详细注释
  - 添加完整的测试用例（83% 覆盖率）
  - 增强 MySQL 配置功能
  - 添加配置重置功能
  - 添加线程安全保护（viperMutex 读写锁）
  - 改进错误处理和验证

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！

## 联系方式

如有问题或建议，请提交 Issue 或联系维护者。
