// Package validator 提供结构体验证功能
//
// 本文件提供基于结构体标签的验证功能：
// - 结构体标签验证
// - validate 标签解析
// - 自动字段名称提取
//
// 使用示例：
//
//	type ServerConfig struct {
//	    Port int `validate:"required,min=1,max=65535" mapstructure:"port"`
//	    Host string `validate:"required,url" mapstructure:"host"`
//	}
//
//	validator := &StructValidator{}
//	if err := validator.Validate(&config); err != nil {
//	    log.Fatal(err)
//	}
package validator

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// StructValidator 结构体验证器
// 支持通过结构体标签定义验证规则
type StructValidator struct {
	tag string // 标签名称
}

// NewStructValidator 创建结构体验证器
func NewStructValidator() *StructValidator {
	return &StructValidator{tag: "validate"}
}

// Validate 验证结构体
// 流程：检查结构体类型 -> 遍历导出字段 -> 解析验证标签 -> 应用验证规则
func (v *StructValidator) Validate(s any) error {
	val := reflect.ValueOf(s)
	if val.Kind() == reflect.Pointer {
		if val.IsNil() {
			return &ValidationError{
				Field: "root",
				Msg:   "结构体指针不能为 nil",
			}
		}
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return &ValidationError{
			Field: "root",
			Msg:   "必须是结构体类型",
		}
	}

	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)

		// 跳过未导出字段
		if !field.CanInterface() {
			continue
		}

		// 获取验证标签
		tag := fieldType.Tag.Get(v.tag)
		if tag == "" || tag == "-" {
			continue
		}

		// 解析验证规则
		rules := v.parseRules(tag)

		// 获取字段名称
		fieldName := v.getFieldName(fieldType)

		// 获取字段值
		fieldValue := field.Interface()

		// 如果字段为零值且不是必需规则，跳过
		if field.IsZero() && !v.hasRequiredRule(rules) {
			continue
		}

		// 应用验证规则
		for _, rule := range rules {
			if err := rule.Validate(fieldName, fieldValue); err != nil {
				return err
			}
		}
	}

	return nil
}

// parseRules 解析验证规则标签
// 标签格式: "required,min=1,max=65555"
func (v *StructValidator) parseRules(tag string) []Rule {
	parts := strings.Split(tag, ",")
	rules := make([]Rule, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		kv := strings.SplitN(part, "=", 2)
		name := strings.ToLower(kv[0])
		var value string
		if len(kv) > 1 {
			value = kv[1]
		}

		rule := v.createRule(name, value)
		if rule != nil {
			rules = append(rules, rule)
		}
	}

	return rules
}

// createRule 创建验证规则
// 根据规则名和参数值构造对应的 Rule 实例
// 支持的规则：required、min=N、max=N、range=MIN,MAX、email、url、enum=V1,V2、regexp=PATTERN:MSG
// 参数无效或规则名未知时返回 nil（由调用方跳过该规则）
func (v *StructValidator) createRule(name, value string) Rule {
	switch name {
	case "required":
		return &Required{}

	case "min":
		min, err := strconv.Atoi(value)
		if err != nil {
			return nil // 无效的规则，跳过
		}
		return &Min{Min: min}

	case "max":
		max, err := strconv.Atoi(value)
		if err != nil {
			return nil
		}
		return &Max{Max: max}

	case "range":
		// 格式: "range=min,max"
		parts := strings.Split(value, ",")
		if len(parts) != 2 {
			return nil
		}
		min, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		max, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err1 != nil || err2 != nil {
			return nil
		}
		return &Range{Min: min, Max: max}

	case "email":
		return &Email{}

	case "url":
		return &URL{}

	case "enum":
		// 格式: "enum=value1,value2,value3"
		values := strings.Split(value, ",")
		enumValues := make([]any, len(values))
		for i, v := range values {
			enumValues[i] = strings.TrimSpace(v)
		}
		return &Enum{Values: enumValues}

	case "regexp":
		// 格式: "regexp=pattern:message"
		parts := strings.SplitN(value, ":", 2)
		pattern := parts[0]
		var msg string
		if len(parts) > 1 {
			msg = parts[1]
		}
		return &RegExp{Pattern: pattern, CustomMsg: msg}

	default:
		return nil
	}
}

// getFieldName 获取字段名称
// 支持标签：mapstructure、json、validate
func (v *StructValidator) getFieldName(field reflect.StructField) string {
	// 优先使用 mapstructure 标签
	if tag := field.Tag.Get("mapstructure"); tag != "" {
		// 处理选项：",omitempty"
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

// hasRequiredRule 检查规则列表中是否包含 Required 规则
func (v *StructValidator) hasRequiredRule(rules []Rule) bool {
	for _, rule := range rules {
		if _, ok := rule.(*Required); ok {
			return true
		}
	}
	return false
}

// ==================== 辅助函数 ====================

// ValidateStruct 验证结构体（全局函数）
// 使用默认 validate 标签创建验证器并执行验证，等价于 NewStructValidator().Validate(s)
func ValidateStruct(s any) error {
	v := NewStructValidator()
	return v.Validate(s)
}

// ValidateAndSetDefaults 验证结构体并设置默认值
// 流程：为零值字段应用 default 标签默认值 -> 执行 validate 标签验证
// 等价于先调用 ApplyDefaults 再调用 ValidateStruct
func ValidateAndSetDefaults(s any) error {
	val := reflect.ValueOf(s)
	if val.Kind() != reflect.Pointer || val.IsNil() {
		return &ValidationError{Field: "root", Msg: "必须是非空指针"}
	}

	val = val.Elem()
	if val.Kind() != reflect.Struct {
		return &ValidationError{Field: "root", Msg: "必须是结构体类型"}
	}

	// 创建验证器实例用于获取字段名
	validator := NewStructValidator()

	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)

		// 跳过未导出字段
		if !field.CanInterface() {
			continue
		}

		// 处理默认值标签
		if defaultTag := fieldType.Tag.Get("default"); defaultTag != "" && field.IsZero() {
			if err := setDefaultValue(&field, defaultTag, fieldType.Type); err != nil {
				return &ValidationError{
					Field: validator.getFieldName(fieldType),
					Msg:   fmt.Sprintf("设置默认值失败: %v", err),
				}
			}
		}
	}

	// 验证结构体
	return ValidateStruct(s)
}

// setDefaultValue 设置字段默认值（调用包级函数）
func setDefaultValue(field *reflect.Value, value string, fieldType reflect.Type) error {
	return SetFieldValue(field, value, fieldType)
}
