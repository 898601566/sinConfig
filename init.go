package config

import (
	"fmt"
	"log"
	"sync"

	// "github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

const (
	// DefaultConfigName 默认配置文件名（不含扩展名）
	DefaultConfigName = "config"
	// DefaultConfigPaths 默认配置文件搜索路径
	DefaultConfigPaths = "."
)

var (
	// configMutex 保护以下全局变量的并发访问：
	// - configPaths: 配置文件搜索路径
	// - configName: 配置文件名
	// - initialized: 初始化状态
	configMutex sync.Mutex
	configPaths []string
	configName  string
	initialized bool
)

// Init 使用默认配置初始化 Viper
// 流程：加锁 -> 幂等检查 -> 设置配置文件名与搜索路径 -> 读取配置文件 -> 标记初始化完成
// 默认在当前目录搜索 config.{yaml,json,toml,...}，配置文件未找到时返回包含搜索路径的错误
// 重复调用是安全的，已初始化时直接返回 nil
func Init() error {
	configMutex.Lock()
	defer configMutex.Unlock()

	// 避免重复初始化（静默返回，不输出日志）
	if initialized {
		return nil
	}

	// 设置默认配置文件名
	if configName == "" {
		configName = DefaultConfigName
	}

	// 设置配置文件名（不含扩展名）
	viper.SetConfigName(configName)

	// 设置默认搜索路径
	if len(configPaths) == 0 {
		viper.AddConfigPath(DefaultConfigPaths)
	} else {
		for _, path := range configPaths {
			viper.AddConfigPath(path)
		}
	}

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// 直接使用内部状态，避免死锁
			paths := configPaths
			if len(paths) == 0 {
				paths = []string{DefaultConfigPaths}
			}
			return fmt.Errorf("配置文件未找到: %s (搜索路径: %v)", configName, paths)
		}
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	// 设置配置热重载（已禁用：viper.WatchConfig 与并发访问不兼容）
	// 	viper.WatchConfig()
	// 	viper.OnConfigChange(func(e fsnotify.Event) {
	// 		log.Printf("配置文件已修改: %s", e.Name)
	// 	})

	initialized = true
	log.Printf("配置加载成功: %s", viper.ConfigFileUsed())
	return nil
}

// InitWithConfigName 使用指定的配置文件名初始化 Viper
// 文件名不含扩展名（如 "app" 对应 app.yaml），扩展名由 Viper 自动识别
// 流程：校验参数 -> 记录文件名 -> 委托 Init 完成初始化
func InitWithConfigName(name string) error {
	if name == "" {
		return fmt.Errorf("配置文件名不能为空")
	}
	configMutex.Lock()
	configName = name
	configMutex.Unlock()
	return Init()
}

// InitWithPath 使用指定的配置文件路径初始化 Viper
// 与 Init 的区别：直接指定完整文件路径（含扩展名），跳过搜索路径机制
// 适用于配置文件不在工作目录的场景（如 /etc/myapp/config.yaml）
func InitWithPath(filepath string) error {
	if filepath == "" {
		return fmt.Errorf("配置文件路径不能为空")
	}

	configMutex.Lock()
	defer configMutex.Unlock()

	// 设置配置文件
	viper.SetConfigFile(filepath)

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return fmt.Errorf("配置文件未找到: %s", filepath)
		}
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	// 设置配置热重载（已禁用：viper.WatchConfig 与并发访问不兼容）
	// 	viper.WatchConfig()
	// 	viper.OnConfigChange(func(e fsnotify.Event) {
	// 		log.Printf("配置文件已修改: %s", e.Name)
	// 	})

	initialized = true
	log.Printf("配置加载成功: %s", viper.ConfigFileUsed())
	return nil
}

// InitWithOptions 使用自定义选项初始化 Viper
// 流程：应用所有选项 -> 委托 Init 完成初始化
// 可用选项：WithConfigName、WithConfigPaths、WithEnvPrefix、WithAutomaticEnv、WithConfigType
func InitWithOptions(opts ...Option) error {
	// 应用配置选项
	for _, opt := range opts {
		opt()
	}

	return Init()
}

// ==================== 配置选项 ====================

// Option 配置选项函数类型
type Option func()

// WithConfigName 设置配置文件名选项
func WithConfigName(name string) Option {
	return func() {
		configMutex.Lock()
		configName = name
		configMutex.Unlock()
	}
}

// WithConfigPaths 设置配置文件搜索路径选项
func WithConfigPaths(paths ...string) Option {
	return func() {
		configMutex.Lock()
		configPaths = append(configPaths, paths...)
		configMutex.Unlock()
	}
}

// WithEnvPrefix 设置环境变量前缀选项
func WithEnvPrefix(prefix string) Option {
	return func() {
		viper.SetEnvPrefix(prefix)
	}
}

// WithAutomaticEnv 启用自动环境变量绑定选项
func WithAutomaticEnv() Option {
	return func() {
		viper.AutomaticEnv()
	}
}

// WithConfigType 设置配置文件类型选项
func WithConfigType(configType string) Option {
	return func() {
		viper.SetConfigType(configType)
	}
}

// ==================== 配置路径管理 ====================

// AddConfigPath 添加配置文件搜索路径
// 未初始化时同步添加到 Viper；初始化后只记录到内部状态，下次 Init 时生效
func AddConfigPath(path string) {
	if path == "" {
		return
	}
	configMutex.Lock()
	defer configMutex.Unlock()
	configPaths = append(configPaths, path)
	if !initialized {
		viper.AddConfigPath(path)
	}
}

// ResetConfigPaths 重置配置文件搜索路径
func ResetConfigPaths() {
	configMutex.Lock()
	defer configMutex.Unlock()
	configPaths = nil
}

// GetConfigPaths 获取当前所有配置文件搜索路径
func GetConfigPaths() []string {
	configMutex.Lock()
	defer configMutex.Unlock()
	if len(configPaths) == 0 {
		return []string{DefaultConfigPaths}
	}
	// 返回副本，避免外部修改
	paths := make([]string, len(configPaths))
	copy(paths, configPaths)
	return paths
}

// ==================== 辅助函数 ====================

// IsInitialized 检查配置是否已初始化
func IsInitialized() bool {
	configMutex.Lock()
	defer configMutex.Unlock()
	return initialized
}

// GetConfigFile 获取当前使用的配置文件路径
func GetConfigFile() string {
	return viper.ConfigFileUsed()
}

// LoadConfigFromEnv 从环境变量加载配置
// 设置前缀并启用自动绑定，后续 Get* 会自动查找 {PREFIX}_{KEY} 形式的环境变量
// 前缀为空时不做任何处理
func LoadConfigFromEnv(prefix string) {
	if prefix == "" {
		return
	}
	viper.SetEnvPrefix(prefix)
	viper.AutomaticEnv()
}

// LoadConfigFromMap 从 Map 加载配置
// 将 map 中的键值对逐项写入 Viper，覆盖同名配置
// 适用于程序运行时动态注入配置的场景
func LoadConfigFromMap(m map[string]any) {
	for key, value := range m {
		viper.Set(key, value)
	}
}

// Reset 重置配置状态
// 清空搜索路径、配置文件名和所有已加载的配置，恢复到未初始化状态
// 主要用于单元测试隔离和重新初始化场景
func Reset() {
	configMutex.Lock()
	defer configMutex.Unlock()
	configPaths = nil
	viper.Reset()
	initialized = false
	configName = ""
}
