// Package validator 提供配置验证功能
//
// 本文件提供配置验证框架的核心功能：
// - 验证接口定义
// - 验证模式（Schema）
// - 字段规则定义
// - 配置验证执行
//
// 使用示例：
//
//	schema := validator.NewSchema().
//	    Field("server.port", true, &validator.Range{Min: 1, Max: 65535}).
//	    Field("server.host", true, &validator.Required{})
//
//	cfg := config.AllSettings()
//	if err := schema.Validate(cfg); err != nil {
//	    log.Fatalf("配置验证失败: %v", err)
//	}
package validator

import (
	"fmt"
	"reflect"
	"strings"
)

// ==================== 接口定义 ====================

// Validator 验证接口
// 所有需要验证的类型都应实现此接口
type Validator interface {
	Validate() error
}

// Rule 验证规则接口
// 定义了验证规则的通用接口，内置实现见 rules.go（Required、Min、Max、Range、Enum、URL、Email、RegExp）
type Rule interface {
	// Validate 验证字段值，key 用于构造错误信息，验证失败时返回 *ValidationError
	Validate(key string, value any) error

	// Message 返回规则的可读描述（如"最小值为 1"）
	Message() string
}

// ==================== 验证错误 ====================

// ValidationError 验证错误
// 表示配置验证失败时的错误信息
type ValidationError struct {
	Field string // 字段名
	Msg   string // 错误消息
}

// Error 实现 error 接口
func (e *ValidationError) Error() string {
	return fmt.Sprintf("配置字段 '%s' 验证失败: %s", e.Field, e.Msg)
}

// ==================== 字段规则 ====================

// FieldRule 字段规则
// 定义了单个字段的验证规则
type FieldRule struct {
	Name     string // 字段名
	Required bool   // 是否必需
	Rules    []Rule // 验证规则列表
	Default  any    // 默认值
}

// ==================== 验证模式 ====================

// Schema 验证模式
// 用于定义和执行配置验证
type Schema struct {
	fields []FieldRule // 字段规则列表
}

// NewSchema 创建验证模式
func NewSchema() *Schema {
	return &Schema{
		fields: make([]FieldRule, 0),
	}
}

// Field 添加字段验证，返回当前实例支持链式调用
func (s *Schema) Field(name string, required bool, rules ...Rule) *Schema {
	s.fields = append(s.fields, FieldRule{
		Name:     name,
		Required: required,
		Rules:    rules,
	})
	return s
}

// FieldWithDefault 添加带默认值的字段验证，返回当前实例支持链式调用
func (s *Schema) FieldWithDefault(name string, defaultValue any, rules ...Rule) *Schema {
	s.fields = append(s.fields, FieldRule{
		Name:     name,
		Required: false, // 有默认值则非必需
		Rules:    rules,
		Default:  defaultValue,
	})
	return s
}

// Validate 验证配置
// 流程：检查必需字段 -> 设置默认值 -> 应用验证规则
func (s *Schema) Validate(cfg map[string]any) error {
	for _, field := range s.fields {
		value, exists := cfg[field.Name]

		// 检查必需字段
		if field.Required && !exists {
			return &ValidationError{
				Field: field.Name,
				Msg:   "字段不能为空",
			}
		}

		// 设置默认值
		if !exists && field.Default != nil {
			cfg[field.Name] = field.Default
			value = field.Default
		}

		// 应用验证规则（如果字段存在或有默认值）
		if exists || field.Default != nil {
			for _, rule := range field.Rules {
				if err := rule.Validate(field.Name, value); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// ValidateStruct 验证结构体
// 流程：解引用指针 -> 检查结构体类型 -> 转换为 map（字段名取 mapstructure/json 标签）-> 复用 Validate
// 适用于已有结构体实例但希望使用 Schema 规则验证的场景
func (s *Schema) ValidateStruct(structPtr any) error {
	val := reflect.ValueOf(structPtr)
	if val.Kind() == reflect.Pointer {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return &ValidationError{
			Field: "root",
			Msg:   "必须是结构体类型",
		}
	}

	// 将结构体转换为 map
	cfg := s.structToMap(val)

	// 验证 map
	return s.Validate(cfg)
}

// structToMap 将结构体转换为 map
func (s *Schema) structToMap(val reflect.Value) map[string]any {
	cfg := make(map[string]any)
	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)

		// 跳过未导出字段
		if !field.CanInterface() {
			continue
		}

		// 获取字段名称（支持 mapstructure 和 json 标签）
		fieldName := s.getFieldName(fieldType)

		// 获取字段值
		cfg[fieldName] = field.Interface()
	}

	return cfg
}

// getFieldName 获取字段名称（支持标签）
func (s *Schema) getFieldName(field reflect.StructField) string {
	// 优先使用 mapstructure 标签
	if tag := field.Tag.Get("mapstructure"); tag != "" {
		// 处理 mapstructure:",omitempty" 等选项
		if idx := strings.Index(tag, ","); idx > 0 {
			return tag[:idx]
		}
		return tag
	}

	// 其次使用 json 标签
	if tag := field.Tag.Get("json"); tag != "" && tag != "-" {
		if idx := strings.Index(tag, ","); idx > 0 {
			return tag[:idx]
		}
		return tag
	}

	// 最后使用字段名
	return field.Name
}
