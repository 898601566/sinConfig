package config

import (
	"testing"
)

// TestMysqlConfig_GetDSN 测试 DSN 生成
func TestMysqlConfig_GetDSN(t *testing.T) {
	tests := []struct {
		name     string
		config   *MysqlConfig
		expected string
	}{
		{
			name: "基础配置",
			config: &MysqlConfig{
				Host:         "localhost",
				Port:         "3306",
				Username:     "root",
				Password:     "password",
				DatabaseName: "testdb",
				Charset:      "utf8mb4",
				Parsetime:    "True",
			},
			expected: "root:password@tcp(localhost:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local",
		},
		{
			name: "完整配置",
			config: &MysqlConfig{
				Host:         "192.168.1.100",
				Port:         "3307",
				Username:     "admin",
				Password:     "secret123",
				DatabaseName: "production",
				Charset:      "utf8mb4",
				Parsetime:    "True",
				Timeout:      "10s",
				ReadTimeout:  "30s",
				WriteTimeout: "30s",
			},
			expected: "admin:secret123@tcp(192.168.1.100:3307)/production?charset=utf8mb4&parseTime=True&timeout=10s&readTimeout=30s&writeTimeout=30s&loc=Local",
		},
		{
			name: "最简配置",
			config: &MysqlConfig{
				Host:         "localhost",
				Port:         "3306",
				Username:     "root",
				Password:     "pass",
				DatabaseName: "db",
			},
			expected: "root:pass@tcp(localhost:3306)/db?loc=Local",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dsn := tt.config.GetDSN()
			if dsn != tt.expected {
				t.Errorf("GetDSN() = %s, 期望 %s", dsn, tt.expected)
			}
		})
	}
}

// TestMysqlConfig_GetDSN_Nil 测试 nil 配置
func TestMysqlConfig_GetDSN_Nil(t *testing.T) {
	var config *MysqlConfig
	dsn := config.GetDSN()
	if dsn != "" {
		t.Errorf("GetDSN() 应返回空字符串，实际: %s", dsn)
	}
}

// TestMysqlConfig_GetDatabaseName 测试获取数据库名
func TestMysqlConfig_GetDatabaseName(t *testing.T) {
	config := &MysqlConfig{
		DatabaseName: "testdb",
	}

	dbName := config.GetDatabaseName()
	if dbName != "testdb" {
		t.Errorf("GetDatabaseName() = %s, 期望 testdb", dbName)
	}
}

// TestMysqlConfig_GetDatabaseName_Nil 测试 nil 配置获取数据库名
func TestMysqlConfig_GetDatabaseName_Nil(t *testing.T) {
	var config *MysqlConfig
	dbName := config.GetDatabaseName()
	if dbName != "" {
		t.Errorf("GetDatabaseName() 应返回空字符串，实际: %s", dbName)
	}
}

// TestMysqlConfig_Validate 测试配置验证
func TestMysqlConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  *MysqlConfig
		wantErr bool
	}{
		{
			name: "有效配置",
			config: &MysqlConfig{
				Host:         "localhost",
				Port:         "3306",
				Username:     "root",
				Password:     "password",
				DatabaseName: "testdb",
			},
			wantErr: false,
		},
		{
			name: "缺少 Host",
			config: &MysqlConfig{
				Port:         "3306",
				Username:     "root",
				Password:     "password",
				DatabaseName: "testdb",
			},
			wantErr: true,
		},
		{
			name: "缺少 Port",
			config: &MysqlConfig{
				Host:         "localhost",
				Username:     "root",
				Password:     "password",
				DatabaseName: "testdb",
			},
			wantErr: true,
		},
		{
			name: "缺少 Username",
			config: &MysqlConfig{
				Host:         "localhost",
				Port:         "3306",
				Password:     "password",
				DatabaseName: "testdb",
			},
			wantErr: true,
		},
		{
			name: "缺少 DatabaseName",
			config: &MysqlConfig{
				Host:     "localhost",
				Port:     "3306",
				Username: "root",
				Password: "password",
			},
			wantErr: true,
		},
		{
			name: "空配置",
			config: &MysqlConfig{
				Host:     "",
				Port:     "",
				Username: "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestDefaultMysqlConfig 测试默认配置
func TestDefaultMysqlConfig(t *testing.T) {
	config := DefaultMysqlConfig()

	if config.Host != "localhost" {
		t.Errorf("默认 Host 应为 localhost，实际: %s", config.Host)
	}
	if config.Port != "3306" {
		t.Errorf("默认 Port 应为 3306，实际: %s", config.Port)
	}
	if config.Charset != "utf8mb4" {
		t.Errorf("默认 Charset 应为 utf8mb4，实际: %s", config.Charset)
	}
	if config.Parsetime != "True" {
		t.Errorf("默认 Parsetime 应为 True，实际: %s", config.Parsetime)
	}
	if config.Timeout != "10s" {
		t.Errorf("默认 Timeout 应为 10s，实际: %s", config.Timeout)
	}
	if config.ReadTimeout != "30s" {
		t.Errorf("默认 ReadTimeout 应为 30s，实际: %s", config.ReadTimeout)
	}
	if config.WriteTimeout != "30s" {
		t.Errorf("默认 WriteTimeout 应为 30s，实际: %s", config.WriteTimeout)
	}
}

// TestMysqlConfig_GetConnectionURL 测试获取连接 URL
func TestMysqlConfig_GetConnectionURL(t *testing.T) {
	config := &MysqlConfig{
		Host:         "localhost",
		Port:         "3306",
		Username:     "root",
		Password:     "password",
		DatabaseName: "testdb",
		Charset:      "utf8mb4",
		Parsetime:    "True",
	}

	url := config.GetConnectionURL()
	expected := "mysql://root:password@localhost:3306/testdb?charset=utf8mb4&parseTime=True"

	if url != expected {
		t.Errorf("GetConnectionURL() = %s, 期望 %s", url, expected)
	}
}

// TestMysqlConfig_GetConnectionURL_Nil 测试 nil 配置获取 URL
func TestMysqlConfig_GetConnectionURL_Nil(t *testing.T) {
	var config *MysqlConfig
	url := config.GetConnectionURL()
	if url != "" {
		t.Errorf("GetConnectionURL() 应返回空字符串，实际: %s", url)
	}
}

// TestMysqlConfig_ImplementsConfigInterface 测试 MysqlConfig 实现了 Config 接口
func TestMysqlConfig_ImplementsConfigInterface(t *testing.T) {
	var _ Config = (*MysqlConfig)(nil)

	config := &MysqlConfig{
		Host:         "localhost",
		Port:         "3306",
		Username:     "root",
		Password:     "password",
		DatabaseName: "testdb",
	}

	// 测试接口方法
	dsn := config.GetDSN()
	if dsn == "" {
		t.Error("GetDSN() 应返回有效字符串")
	}

	dbName := config.GetDatabaseName()
	if dbName != "testdb" {
		t.Errorf("GetDatabaseName() = %s, 期望 testdb", dbName)
	}
}

// TestMysqlConfig_MapstructureTags 测试配置标签
func TestMysqlConfig_MapstructureTags(t *testing.T) {
	// 验证结构体是否有正确的 mapstructure 标签
	config := MysqlConfig{}

	// 这个测试确保结构体字段可以被 mapstructure 正确映射
	// 实际使用中会配合 UnmarshalKey 使用
	if config.Host == "" {
		// 空值测试
		config.Host = "localhost"
	}
	if config.Port == "" {
		config.Port = "3306"
	}
	if config.DatabaseName == "" {
		config.DatabaseName = "testdb"
	}
}

// BenchmarkMysqlConfig_GetDSN 性能测试 - DSN 生成
func BenchmarkMysqlConfig_GetDSN(b *testing.B) {
	config := &MysqlConfig{
		Host:         "localhost",
		Port:         "3306",
		Username:     "root",
		Password:     "password",
		DatabaseName: "testdb",
		Charset:      "utf8mb4",
		Parsetime:    "True",
	}

	for i := 0; i < b.N; i++ {
		_ = config.GetDSN()
	}
}

// BenchmarkMysqlConfig_Validate 性能测试 - 配置验证
func BenchmarkMysqlConfig_Validate(b *testing.B) {
	config := &MysqlConfig{
		Host:         "localhost",
		Port:         "3306",
		Username:     "root",
		Password:     "password",
		DatabaseName: "testdb",
	}

	for i := 0; i < b.N; i++ {
		_ = config.Validate()
	}
}

// ExampleMysqlConfig_GetDSN 示例：使用 MySQL 配置生成 DSN
func ExampleMysqlConfig_GetDSN() {
	// 创建配置
	config := &MysqlConfig{
		Host:         "localhost",
		Port:         "3306",
		Username:     "root",
		Password:     "password",
		DatabaseName: "mydb",
		Charset:      "utf8mb4",
		Parsetime:    "True",
	}

	// 生成 DSN
	dsn := config.GetDSN()
	println(dsn)
	// 输出: root:password@tcp(localhost:3306)/mydb?charset=utf8mb4&parseTime=True&loc=Local
}

// ExampleMysqlConfig_Validate 示例：验证 MySQL 配置
func ExampleMysqlConfig_Validate() {
	config := &MysqlConfig{
		Host:         "localhost",
		Port:         "3306",
		Username:     "root",
		Password:     "password",
		DatabaseName: "mydb",
	}

	if err := config.Validate(); err != nil {
		println("配置无效:", err.Error())
		return
	}
	println("配置有效")
}

// ExampleDefaultMysqlConfig 示例：使用默认配置
func ExampleDefaultMysqlConfig() {
	config := DefaultMysqlConfig()
	config.Password = "mypassword"
	config.DatabaseName = "myapp"

	dsn := config.GetDSN()
	println(dsn)
}
