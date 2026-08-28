// Package validator 验证器单元测试
package validator

import (
	"testing"
)

// TestSchema 测试验证模式
func TestSchema(t *testing.T) {
	// 创建测试配置
	cfg := map[string]any{
		"server.port": 8080,
		"server.host": "localhost",
		"app.name":    "TestApp",
	}

	// 创建验证模式
	schema := NewSchema().
		Field("server.port", true, &Range{Min: 1, Max: 65535}).
		Field("server.host", true, &Required{}).
		Field("app.name", true, &Required{})

	// 验证配置
	if err := schema.Validate(cfg); err != nil {
		t.Errorf("验证失败: %v", err)
	}
}

// TestSchema_RequiredFieldMissing 测试缺少必需字段
func TestSchema_RequiredFieldMissing(t *testing.T) {
	cfg := map[string]any{
		"server.port": 8080,
		// server.host 缺失
	}

	schema := NewSchema().
		Field("server.port", true, &Range{Min: 1, Max: 65535}).
		Field("server.host", true, &Required{})

	err := schema.Validate(cfg)
	if err == nil {
		t.Error("应该返回错误，但验证通过了")
	}

	validationErr, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("错误类型应该是 ValidationError")
	}

	if validationErr.Field != "server.host" {
		t.Errorf("字段名应该是 'server.host'，实际是 '%s'", validationErr.Field)
	}
}

// TestSchema_RangeValidation 测试范围验证
func TestSchema_RangeValidation(t *testing.T) {
	tests := []struct {
		name    string
		value   int
		min     int
		max     int
		wantErr bool
	}{
		{"正常值", 8080, 1, 65535, false},
		{"太小", 0, 1, 65535, true},
		{"太大", 70000, 1, 65535, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := map[string]any{
				"port": tt.value,
			}

			schema := NewSchema().
				Field("port", true, &Range{Min: tt.min, Max: tt.max})

			err := schema.Validate(cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("验证结果不符合预期，wantErr=%v, err=%v", tt.wantErr, err)
			}
		})
	}
}

// TestSchema_DefaultValue 测试默认值
func TestSchema_DefaultValue(t *testing.T) {
	cfg := map[string]any{
		// app.version 缺失，会使用默认值
	}

	schema := NewSchema().
		FieldWithDefault("app.version", "1.0.0")

	err := schema.Validate(cfg)
	if err != nil {
		t.Errorf("验证失败: %v", err)
	}

	// 检查默认值是否已设置
	version, exists := cfg["app.version"]
	if !exists {
		t.Error("默认值未设置")
	}

	if version != "1.0.0" {
		t.Errorf("默认值应该是 '1.0.0'，实际是 '%v'", version)
	}
}

// TestRequired 测试 Required 规则
func TestRequired(t *testing.T) {
	rule := &Required{}

	tests := []struct {
		name    string
		value   any
		wantErr bool
	}{
		{"字符串为空", "", true},
		{"字符串正常", "test", false},
		{"nil值", nil, true},
		{"整数", 123, false},
		{"布尔值", true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := rule.Validate("test", tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("验证结果不符合预期，wantErr=%v, err=%v", tt.wantErr, err)
			}
		})
	}
}

// TestRange 测试 Range 规则
func TestRange(t *testing.T) {
	rule := &Range{Min: 1, Max: 100}

	tests := []struct {
		name    string
		value   any
		wantErr bool
	}{
		{"在范围内", 50, false},
		{"小于最小值", 0, true},
		{"大于最大值", 101, true},
		{"字符串转整数", "50", false},
		{"无效字符串", "abc", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := rule.Validate("test", tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("验证结果不符合预期，wantErr=%v, err=%v", tt.wantErr, err)
			}
		})
	}
}

// TestEmail 测试 Email 规则
func TestEmail(t *testing.T) {
	rule := &Email{}

	tests := []struct {
		name    string
		value   any
		wantErr bool
	}{
		{"有效邮箱", "test@example.com", false},
		{"无效邮箱-缺少@", "testexample.com", true},
		{"无效邮箱-缺少域名", "test@", true},
		{"非字符串类型", 123, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := rule.Validate("email", tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("验证结果不符合预期，wantErr=%v, err=%v", tt.wantErr, err)
			}
		})
	}
}

// TestURL 测试 URL 规则
func TestURL(t *testing.T) {
	rule := &URL{}

	tests := []struct {
		name    string
		value   any
		wantErr bool
	}{
		{"有效HTTP URL", "http://example.com", false},
		{"有效HTTPS URL", "https://example.com", false},
		{"无效URL", "ht!tp://example.com", true},
		{"非字符串类型", 123, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := rule.Validate("url", tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("验证结果不符合预期，wantErr=%v, err=%v", tt.wantErr, err)
			}
		})
	}
}

// TestEnum 测试 Enum 规则
func TestEnum(t *testing.T) {
	rule := &Enum{Values: []any{"dev", "test", "prod"}}

	tests := []struct {
		name    string
		value   any
		wantErr bool
	}{
		{"枚举值1", "dev", false},
		{"枚举值2", "prod", false},
		{"非枚举值", "staging", true},
		{"类型不同", 123, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := rule.Validate("env", tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("验证结果不符合预期，wantErr=%v, err=%v", tt.wantErr, err)
			}
		})
	}
}

// TestStructValidator 测试结构体验证器
func TestStructValidator(t *testing.T) {
	type TestConfig struct {
		Port int    `validate:"required,min=1,max=65535"`
		Host string `validate:"required"`
	}

	tests := []struct {
		name    string
		config  TestConfig
		wantErr bool
	}{
		{
			name:    "有效配置",
			config:  TestConfig{Port: 8080, Host: "localhost"},
			wantErr: false,
		},
		{
			name:    "端口太小",
			config:  TestConfig{Port: 0, Host: "localhost"},
			wantErr: true,
		},
		{
			name:    "端口太大",
			config:  TestConfig{Port: 70000, Host: "localhost"},
			wantErr: true,
		},
		{
			name:    "缺少必需字段",
			config:  TestConfig{Port: 8080, Host: ""},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewStructValidator()
			err := validator.Validate(&tt.config)

			if (err != nil) != tt.wantErr {
				t.Errorf("验证结果不符合预期，wantErr=%v, err=%v", tt.wantErr, err)
			}
		})
	}
}

// TestDefaults 测试默认值管理器
func TestDefaults(t *testing.T) {
	defaults := NewDefaults()
	defaults.Set("app.name", "TestApp")
	defaults.Set("app.version", "1.0.0")

	// 测试 Get
	if value := defaults.Get("app.name"); value != "TestApp" {
		t.Errorf("默认值应该是 'TestApp'，实际是 '%v'", value)
	}

	// 测试 Apply
	cfg := map[string]any{}
	defaults.Apply(cfg)

	if name := cfg["app.name"]; name != "TestApp" {
		t.Errorf("应用默认值后应该是 'TestApp'，实际是 '%v'", name)
	}

	if version := cfg["app.version"]; version != "1.0.0" {
		t.Errorf("应用默认值后应该是 '1.0.0'，实际是 '%v'", version)
	}
}

// TestApplyDefaults 测试应用默认值到结构体
func TestApplyDefaults(t *testing.T) {
	type TestConfig struct {
		Port    int    `default:"8080"`
		Host    string `default:"localhost"`
		Timeout string `default:"30s"`
	}

	var config TestConfig
	// 所有字段都是零值

	err := ApplyDefaults(&config)
	if err != nil {
		t.Fatalf("应用默认值失败: %v", err)
	}

	if config.Port != 8080 {
		t.Errorf("Port 默认值应该是 8080，实际是 %d", config.Port)
	}

	if config.Host != "localhost" {
		t.Errorf("Host 默认值应该是 'localhost'，实际是 '%s'", config.Host)
	}

	if config.Timeout != "30s" {
		t.Errorf("Timeout 默认值应该是 '30s'，实际是 '%s'", config.Timeout)
	}
}
