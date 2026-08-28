// Package validator 提供内置验证规则
//
// 本文件提供了常用的验证规则实现：
// - Required（必需）
// - Min/Max（范围）
// - Range（区间）
// - Enum（枚举）
// - Email（邮箱）
// - URL（URL）
// - RegExp（正则表达式）
//
// 使用示例：
//
//	schema := validator.NewSchema().
//	    Field("server.port", true, &validator.Range{Min: 1, Max: 65535}).
//	    Field("admin.email", true, &validator.Email{})
package validator

import (
	"fmt"
	"net/mail"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

// ==================== 辅助函数 ====================

// toInt 将任意类型转换为整数
// 支持所有 int/uint 系列、float 系列（截断小数）和数字字符串
// 类型不支持或字符串解析失败时返回错误
func toInt(value any) (int, error) {
	switch v := value.(type) {
	case int:
		return v, nil
	case int8:
		return int(v), nil
	case int16:
		return int(v), nil
	case int32:
		return int(v), nil
	case int64:
		return int(v), nil
	case uint:
		return int(v), nil
	case uint8:
		return int(v), nil
	case uint16:
		return int(v), nil
	case uint32:
		return int(v), nil
	case uint64:
		return int(v), nil
	case float32:
		return int(v), nil
	case float64:
		return int(v), nil
	case string:
		parsed, err := strconv.Atoi(v)
		if err != nil {
			return 0, fmt.Errorf("无法转换为整数: %w", err)
		}
		return parsed, nil
	default:
		return 0, fmt.Errorf("类型不支持: %T", value)
	}
}

// ==================== 必需规则 ====================

// Required 必需规则
// 验证字段值不能为空
type Required struct{}

// Validate 验证值是否非空
func (r *Required) Validate(key string, value any) error {
	if value == nil {
		return &ValidationError{Field: key, Msg: "不能为空"}
	}

	// 检查字符串是否为空
	if str, ok := value.(string); ok && strings.TrimSpace(str) == "" {
		return &ValidationError{Field: key, Msg: "不能为空字符串"}
	}

	return nil
}

// Message 返回规则描述
func (r *Required) Message() string {
	return "该字段为必需"
}

// ==================== 范围规则 ====================

// Min 最小值规则
// 验证数值必须大于等于指定值
type Min struct {
	Min int
}

// Validate 验证值是否大于等于最小值
func (r *Min) Validate(key string, value any) error {
	val, err := toInt(value)
	if err != nil {
		return &ValidationError{Field: key, Msg: err.Error()}
	}

	if val < r.Min {
		return &ValidationError{
			Field: key,
			Msg:   fmt.Sprintf("不能小于 %d", r.Min),
		}
	}
	return nil
}

// Message 返回规则描述
func (r *Min) Message() string {
	return fmt.Sprintf("最小值为 %d", r.Min)
}

// Max 最大值规则
// 验证数值必须小于等于指定值
type Max struct {
	Max int
}

// Validate 验证值是否小于等于最大值
func (r *Max) Validate(key string, value any) error {
	val, err := toInt(value)
	if err != nil {
		return &ValidationError{Field: key, Msg: err.Error()}
	}

	if val > r.Max {
		return &ValidationError{
			Field: key,
			Msg:   fmt.Sprintf("不能大于 %d", r.Max),
		}
	}
	return nil
}

// Message 返回规则描述
func (r *Max) Message() string {
	return fmt.Sprintf("最大值为 %d", r.Max)
}

// Range 范围规则
// 验证数值必须在指定区间内（闭区间，含边界值）
type Range struct {
	Min, Max int // 最小值和最大值（含）
}

// Validate 验证值是否在范围内
func (r *Range) Validate(key string, value any) error {
	val, err := toInt(value)
	if err != nil {
		return &ValidationError{Field: key, Msg: err.Error()}
	}

	if val < r.Min || val > r.Max {
		return &ValidationError{
			Field: key,
			Msg:   fmt.Sprintf("必须在 %d 到 %d 之间", r.Min, r.Max),
		}
	}
	return nil
}

// Message 返回规则描述
func (r *Range) Message() string {
	return fmt.Sprintf("值必须在 %d 到 %d 之间", r.Min, r.Max)
}

// ==================== 枚举规则 ====================

// Enum 枚举规则
// 验证值必须是指定值之一
type Enum struct {
	Values []any
}

// Validate 验证值是否在枚举列表中
func (r *Enum) Validate(key string, value any) error {
	for _, v := range r.Values {
		// 使用 reflect.DeepEqual 进行比较，支持不同类型的比较
		if reflect.DeepEqual(v, value) {
			return nil
		}

		// 特殊处理：整数和字符串的比较
		if strVal, ok := value.(string); ok {
			if enumStr, ok := v.(string); ok && strVal == enumStr {
				return nil
			}
		}
	}

	return &ValidationError{
		Field: key,
		Msg:   fmt.Sprintf("必须是以下值之一: %v", r.Values),
	}
}

// Message 返回规则描述
func (r *Enum) Message() string {
	return fmt.Sprintf("必须是以下值之一: %v", r.Values)
}

// ==================== 格式规则 ====================

// URL URL 格式规则
// 验证值必须是有效的 URL
type URL struct{}

// Validate 验证值是否为有效的 URL
func (r *URL) Validate(key string, value any) error {
	str, ok := value.(string)
	if !ok {
		return &ValidationError{Field: key, Msg: "必须是字符串类型"}
	}

	_, err := url.Parse(str)
	if err != nil {
		return &ValidationError{Field: key, Msg: fmt.Sprintf("无效的 URL: %v", err)}
	}

	return nil
}

// Message 返回规则描述
func (r *URL) Message() string {
	return "必须是有效的 URL"
}

// Email 邮箱格式规则
// 验证值必须是有效的邮箱地址
type Email struct{}

// Validate 验证值是否为有效的邮箱地址
func (r *Email) Validate(key string, value any) error {
	str, ok := value.(string)
	if !ok {
		return &ValidationError{Field: key, Msg: "必须是字符串类型"}
	}

	// 使用标准库验证邮箱
	_, err := mail.ParseAddress(str)
	if err != nil {
		return &ValidationError{Field: key, Msg: "无效的邮箱格式"}
	}

	// 额外检查：必须包含 @ 符号
	if !strings.Contains(str, "@") {
		return &ValidationError{Field: key, Msg: "无效的邮箱格式"}
	}

	return nil
}

// Message 返回规则描述
func (r *Email) Message() string {
	return "必须是有效的邮箱地址"
}

// ==================== 正则表达式规则 ====================

// RegExp 正则表达式规则
// 验证值是否匹配指定的正则表达式
type RegExp struct {
	Pattern   string // 正则表达式模式
	CustomMsg string // 自定义错误消息
}

// Validate 验证值是否匹配正则表达式
func (r *RegExp) Validate(key string, value any) error {
	str, ok := value.(string)
	if !ok {
		return &ValidationError{Field: key, Msg: "必须是字符串类型"}
	}

	matched, err := regexp.MatchString(r.Pattern, str)
	if err != nil {
		return &ValidationError{Field: key, Msg: fmt.Sprintf("正则表达式错误: %v", err)}
	}

	if !matched {
		msg := r.CustomMsg
		if msg == "" {
			msg = fmt.Sprintf("不匹配模式: %s", r.Pattern)
		}
		return &ValidationError{Field: key, Msg: msg}
	}

	return nil
}

// Message 返回规则描述
func (r *RegExp) Message() string {
	if r.CustomMsg != "" {
		return r.CustomMsg
	}
	return fmt.Sprintf("必须匹配正则表达式: %s", r.Pattern)
}
