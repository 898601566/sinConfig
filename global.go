package config

import (
	"sync"
	"time"

	"github.com/898601566/sinConfig/validator"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// defaultConfigMutex 保护 viper.SetDefault 的并发调用
// viper.SetDefault 不是线程安全的，多个 goroutine 同时调用会导致 panic
var defaultConfigMutex sync.Mutex

// viperMutex 保护所有 Viper 配置访问的并发调用
// Viper 内部使用 map，当使用 WatchConfig() 时，多个 goroutine 同时读写会导致 panic
// 使用读写锁优化性能：多个读操作可以并发，写操作独占
var viperMutex sync.RWMutex

// GetString 获取字符串配置值（线程安全）
func GetString(key string) string {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.GetString(key)
}

// GetInt 获取整数值（线程安全）
func GetInt(key string) int {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.GetInt(key)
}

// GetInt64 获取 int64 值（线程安全）
func GetInt64(key string) int64 {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.GetInt64(key)
}

// GetBool 获取布尔值（线程安全）
func GetBool(key string) bool {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.GetBool(key)
}

// GetFloat64 获取浮点数值（线程安全）
func GetFloat64(key string) float64 {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.GetFloat64(key)
}

// GetTime 获取时间值（线程安全）
func GetTime(key string) time.Time {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.GetTime(key)
}

// GetDuration 获取时长值（线程安全）
func GetDuration(key string) time.Duration {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.GetDuration(key)
}

// GetStringSlice 获取字符串数组（线程安全）
func GetStringSlice(key string) []string {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.GetStringSlice(key)
}

// GetIntSlice 获取整数数组（线程安全）
func GetIntSlice(key string) []int {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.GetIntSlice(key)
}

// GetStringMap 获取 map[string]any（线程安全）
func GetStringMap(key string) map[string]any {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.GetStringMap(key)
}

// GetStringMapString 获取 map[string]string（线程安全）
func GetStringMapString(key string) map[string]string {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.GetStringMapString(key)
}

// getWithPrefix 获取带前缀的配置值（泛型内部实现，线程安全）
// 拼接 "prefix.key" 作为完整键名，配置值等于零值时视为未配置并返回 defaultValue
// 供 GetIntWithPrefix、GetFloat64WithPrefix 复用，减少重复代码
func getWithPrefix[T comparable](getter func(string) T, prefix, key string, defaultValue T) T {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	configKey := prefix + "." + key
	if value := getter(configKey); value != defaultValue {
		return value
	}
	return defaultValue
}

// GetStringWithPrefix 获取带前缀的字符串配置，不存在时返回 defaultValue（线程安全）
func GetStringWithPrefix(prefix, key, defaultValue string) string {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	configKey := prefix + "." + key
	if value := viper.GetString(configKey); value != "" {
		return value
	}
	return defaultValue
}

// GetIntWithPrefix 获取带前缀的整数配置，不存在时返回 defaultValue（线程安全）
func GetIntWithPrefix(prefix string, key string, defaultValue int) int {
	return getWithPrefix(viper.GetInt, prefix, key, defaultValue)
}

// GetBoolWithPrefix 获取带前缀的布尔配置，不存在时返回 defaultValue（线程安全）
func GetBoolWithPrefix(prefix string, key string, defaultValue bool) bool {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	configKey := prefix + "." + key
	if viper.IsSet(configKey) {
		return viper.GetBool(configKey)
	}
	return defaultValue
}

// GetFloat64WithPrefix 获取带前缀的浮点数配置，不存在时返回 defaultValue（线程安全）
func GetFloat64WithPrefix(prefix string, key string, defaultValue float64) float64 {
	return getWithPrefix(viper.GetFloat64, prefix, key, defaultValue)
}

// SetDefaultsWithPrefix 批量设置带前缀的默认值
// 为 map 中的每个键拼装 "prefix.key" 后调用 viper.SetDefault
// 默认值仅在配置文件和环境变量中不存在该键时生效
func SetDefaultsWithPrefix(prefix string, defaults map[string]any) {
	defaultConfigMutex.Lock()
	defer defaultConfigMutex.Unlock()

	for key, value := range defaults {
		configKey := prefix + "." + key
		viper.SetDefault(configKey, value)
	}
}

// ==================== 配置操作 ====================

// Set 设置配置值，只在内存中有效（线程安全）
func Set(key string, value any) {
	viperMutex.Lock()
	defer viperMutex.Unlock()
	viper.Set(key, value)
}

// IsSet 检查配置键是否存在（线程安全）
func IsSet(key string) bool {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.IsSet(key)
}

// AllKeys 获取所有配置键（线程安全）
func AllKeys() []string {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.AllKeys()
}

// AllSettings 获取所有配置项（线程安全）
func AllSettings() map[string]any {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.AllSettings()
}

// ==================== 结构体绑定 ====================

// UnmarshalKey 将配置键的值反序列化到结构体（线程安全）
func UnmarshalKey(key string, rawVal any) error {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.UnmarshalKey(key, rawVal)
}

// Unmarshal 将所有配置反序列化到结构体（线程安全）
func Unmarshal(rawVal any) error {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.Unmarshal(rawVal)
}

// ==================== 环境变量绑定 ====================

// SetEnvPrefix 设置环境变量的前缀（线程安全）
func SetEnvPrefix(prefix string) {
	viperMutex.Lock()
	defer viperMutex.Unlock()
	viper.SetEnvPrefix(prefix)
}

// AutomaticEnv 自动绑定环境变量（线程安全）
func AutomaticEnv() {
	viperMutex.Lock()
	defer viperMutex.Unlock()
	viper.AutomaticEnv()
}

// BindEnv 绑定配置键到环境变量（线程安全）
func BindEnv(key string, envkeys ...string) error {
	viperMutex.Lock()
	defer viperMutex.Unlock()
	return viper.BindEnv(append([]string{key}, envkeys...)...)
}

// ==================== 配置文件监控 ====================

// WatchConfig 开始监控配置文件变化（线程安全）
func WatchConfig() {
	viperMutex.Lock()
	defer viperMutex.Unlock()
	viper.WatchConfig()
}

// OnConfigChange 设置配置变更的回调函数（线程安全）
func OnConfigChange(fn func(in fsnotify.Event)) {
	viperMutex.Lock()
	defer viperMutex.Unlock()
	viper.OnConfigChange(fn)
}

// ==================== 辅助函数 ====================

// Get 获取配置值（线程安全）
func Get(key string) any {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.Get(key)
}

// GetSizeInBytes 获取带单位的字节大小（线程安全）
func GetSizeInBytes(key string) uint {
	viperMutex.RLock()
	defer viperMutex.RUnlock()
	return viper.GetSizeInBytes(key)
}

// ==================== 配置验证 API ====================

// ValidateConfig 验证配置
// 流程：类型断言检查验证模式 -> 获取全部配置 -> 执行模式验证
// schema 参数需实现 Validate(map[string]any) error 方法（通常是 *validator.Schema）
func ValidateConfig(schema any) error {
	// 类型断言：检查是否是 validator.Schema
	if s, ok := schema.(interface {
		Validate(map[string]any) error
	}); ok {
		cfg := AllSettings()
		return s.Validate(cfg)
	}

	return &validator.ValidationError{
		Field: "schema",
		Msg:   "无效的验证模式类型",
	}
}

// ValidateStruct 验证结构体配置
// 基于 validate 标签验证结构体字段，委托给 validator 包实现
func ValidateStruct(s any) error {
	return validator.ValidateStruct(s)
}

// ApplyDefaults 应用默认值到结构体
// 基于 default 标签为零值字段设置默认值，委托给 validator 包实现
func ApplyDefaults(s any) error {
	return validator.ApplyDefaults(s)
}
