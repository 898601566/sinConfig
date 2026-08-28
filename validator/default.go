// Package validator 提供默认值管理功能
//
// 本文件提供配置默认值管理：
// - 默认值设置
// - 应用到配置 map
// - 应用到结构体
//
// 使用示例：
//
//	defaults := validator.NewDefaults()
//	defaults.Set("server.port", 8080)
//	defaults.Apply(cfg)
package validator

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Defaults 默认值管理器
// 管理配置的默认值
type Defaults struct {
	defaults map[string]any
}

// NewDefaults 创建默认值管理器
func NewDefaults() *Defaults {
	return &Defaults{
		defaults: make(map[string]any),
	}
}

// Set 设置默认值
func (d *Defaults) Set(key string, value any) {
	d.defaults[key] = value
}

// Get 获取默认值，不存在则返回 nil
func (d *Defaults) Get(key string) any {
	return d.defaults[key]
}

// Apply 应用默认值到配置 map
// 仅为不存在的配置键设置默认值，不覆盖已有配置
// 通常传入 config.AllSettings() 的返回值
func (d *Defaults) Apply(cfg map[string]any) {
	for key, defaultValue := range d.defaults {
		if _, exists := cfg[key]; !exists {
			cfg[key] = defaultValue
		}
	}
}

// ApplyToStruct 应用默认值到结构体
// 流程：检查非空指针 -> 遍历导出字段 -> 为零值字段应用 default 标签默认值
// 只处理零值字段，已有值的字段不受影响
// 支持的默认值标签形式：default:"字符串"、default:123、default:true、default:"a,b,c"（字符串数组）、default:30s（时长）
func (d *Defaults) ApplyToStruct(s any) error {
	val := reflect.ValueOf(s)
	if val.Kind() != reflect.Pointer || val.IsNil() {
		return &ValidationError{Field: "root", Msg: "必须是非空指针"}
	}

	val = val.Elem()
	if val.Kind() != reflect.Struct {
		return &ValidationError{Field: "root", Msg: "必须是结构体类型"}
	}

	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)

		// 跳过未导出字段或非零值字段
		if !field.CanInterface() || !field.IsZero() {
			continue
		}

		// 获取默认值标签
		defaultTag := fieldType.Tag.Get("default")
		if defaultTag == "" {
			continue
		}

		// 解析并设置默认值
		if err := d.setFieldValue(&field, defaultTag, fieldType.Type); err != nil {
			return &ValidationError{
				Field: fieldType.Name,
				Msg:   fmt.Sprintf("设置默认值失败: %v", err),
			}
		}
	}

	return nil
}

// ==================== 默认值设置辅助函数 ====================

// SetFieldValue 设置字段值的包级函数
// 将字符串形式的值按字段类型解析并写入：string、int/uint 系列、float 系列、
// bool、[]string（逗号分隔）、any、time.Duration（结构体类型的特殊处理）
// 类型不支持或解析失败时返回错误
func SetFieldValue(field *reflect.Value, value string, fieldType reflect.Type) error {
	switch fieldType.Kind() {
	case reflect.String:
		field.SetString(value)

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		val, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return fmt.Errorf("无法转换为整数: %w", err)
		}
		field.SetInt(val)

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		val, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return fmt.Errorf("无法转换为无符号整数: %w", err)
		}
		field.SetUint(val)

	case reflect.Float32, reflect.Float64:
		val, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("无法转换为浮点数: %w", err)
		}
		field.SetFloat(val)

	case reflect.Bool:
		val, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("无法转换为布尔值: %w", err)
		}
		field.SetBool(val)

	case reflect.Slice:
		if fieldType.Elem().Kind() == reflect.String {
			// 字符串数组
			values := strings.Split(value, ",")
			slice := reflect.MakeSlice(fieldType, len(values), len(values))
			for i, v := range values {
				slice.Index(i).SetString(strings.TrimSpace(v))
			}
			field.Set(slice)
		} else {
			return fmt.Errorf("不支持的切片类型: %v", fieldType.Elem().Kind())
		}

	case reflect.Interface:
		// 接口类型，直接设置为字符串
		field.Set(reflect.ValueOf(value))

	case reflect.Struct:
		// 特殊处理 time.Duration
		if fieldType == reflect.TypeOf(time.Duration(0)) {
			duration, err := time.ParseDuration(value)
			if err != nil {
				return fmt.Errorf("无法转换为时长: %w", err)
			}
			field.Set(reflect.ValueOf(duration))
		} else {
			return fmt.Errorf("不支持的结构体类型: %v", fieldType)
		}

	default:
		return fmt.Errorf("不支持的类型: %v", fieldType.Kind())
	}

	return nil
}

// setFieldValue 设置字段值（调用包级函数）
func (d *Defaults) setFieldValue(field *reflect.Value, value string, fieldType reflect.Type) error {
	return SetFieldValue(field, value, fieldType)
}

// ==================== 全局辅助函数 ====================

// ApplyDefaults 应用默认值到结构体（全局函数）
// 等价于 NewDefaults().ApplyToStruct(s)，详见 ApplyToStruct 的标签说明
func ApplyDefaults(s any) error {
	d := NewDefaults()
	return d.ApplyToStruct(s)
}
