package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

// TestInit 测试默认配置初始化
func TestInit(t *testing.T) {
	// 创建临时配置文件
	tmpDir := t.TempDir()
	configContent := []byte("server:\n  port: 8080\n  host: localhost")
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, configContent, 0644); err != nil {
		t.Fatalf("创建测试配置文件失败: %v", err)
	}

	// 重置全局状态
	Reset()

	// 设置配置文件路径
	originalDir, _ := os.Getwd()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("切换目录失败: %v", err)
	}
	defer func() {
		os.Chdir(originalDir)
		Reset()
	}()

	// 测试初始化
	if err := Init(); err != nil {
		t.Fatalf("Init() 失败: %v", err)
	}

	// 验证配置已加载
	if !IsInitialized() {
		t.Error("配置应该已初始化")
	}

	// 验证配置值
	if port := GetInt("server.port"); port != 8080 {
		t.Errorf("期望端口 8080，实际 %d", port)
	}

	if host := GetString("server.host"); host != "localhost" {
		t.Errorf("期望 host localhost，实际 %s", host)
	}
}

// TestInitWithConfigName 测试使用自定义配置文件名初始化
func TestInitWithConfigName(t *testing.T) {
	tmpDir := t.TempDir()

	// 创建自定义配置文件
	configContent := []byte("app:\n  name: testapp\n  version: 1.0.0")
	configPath := filepath.Join(tmpDir, "app.yaml")
	if err := os.WriteFile(configPath, configContent, 0644); err != nil {
		t.Fatalf("创建测试配置文件失败: %v", err)
	}

	// 重置全局状态
	Reset()

	originalDir, _ := os.Getwd()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("切换目录失败: %v", err)
	}
	defer func() {
		os.Chdir(originalDir)
		Reset()
	}()

	// 测试使用自定义配置文件名初始化
	if err := InitWithConfigName("app"); err != nil {
		t.Fatalf("InitWithConfigName() 失败: %v", err)
	}

	// 验证配置值
	if name := GetString("app.name"); name != "testapp" {
		t.Errorf("期望应用名 testapp，实际 %s", name)
	}

	if version := GetString("app.version"); version != "1.0.0" {
		t.Errorf("期望版本 1.0.0，实际 %s", version)
	}
}

// TestInitWithConfigName_Empty 测试空配置文件名
func TestInitWithConfigName_Empty(t *testing.T) {
	err := InitWithConfigName("")
	if err == nil {
		t.Error("期望返回错误，实际返回 nil")
	}
}

// TestInitWithPath 测试使用完整路径初始化
func TestInitWithPath(t *testing.T) {
	tmpDir := t.TempDir()

	// 创建配置文件
	configContent := []byte("test:\n  value: frompath")
	configPath := filepath.Join(tmpDir, "test.yaml")
	if err := os.WriteFile(configPath, configContent, 0644); err != nil {
		t.Fatalf("创建测试配置文件失败: %v", err)
	}

	// 重置全局状态
	Reset()
	defer Reset()

	// 测试使用完整路径初始化
	if err := InitWithPath(configPath); err != nil {
		t.Fatalf("InitWithPath() 失败: %v", err)
	}

	// 验证配置值
	if value := GetString("test.value"); value != "frompath" {
		t.Errorf("期望值 frompath，实际 %s", value)
	}
}

// TestInitWithPath_Empty 测试空路径
func TestInitWithPath_Empty(t *testing.T) {
	Reset()

	err := InitWithPath("")
	if err == nil {
		t.Error("期望返回错误，实际返回 nil")
	}
}

// TestInitWithOptions 测试使用选项初始化
func TestInitWithOptions(t *testing.T) {
	tmpDir := t.TempDir()

	// 创建配置文件
	configContent := []byte("server:\n  port: 9090")
	configPath := filepath.Join(tmpDir, "custom.yaml")
	if err := os.WriteFile(configPath, configContent, 0644); err != nil {
		t.Fatalf("创建测试配置文件失败: %v", err)
	}

	// 重置全局状态
	Reset()
	defer Reset()

	// 测试使用选项初始化
	err := InitWithOptions(
		WithConfigName("custom"),
		WithConfigPaths(tmpDir),
	)
	if err != nil {
		t.Fatalf("InitWithOptions() 失败: %v", err)
	}

	// 验证配置值
	if port := GetInt("server.port"); port != 9090 {
		t.Errorf("期望端口 9090，实际 %d", port)
	}
}

// TestAddConfigPath 测试添加配置路径
func TestAddConfigPath(t *testing.T) {
	Reset()

	// 添加路径
	AddConfigPath("/etc/myapp")
	AddConfigPath("./config")

	paths := GetConfigPaths()
	if len(paths) < 2 {
		t.Errorf("期望至少 2 个路径，实际 %d", len(paths))
	}
}

// TestResetConfigPaths 测试重置配置路径
func TestResetConfigPaths(t *testing.T) {
	// 添加路径
	AddConfigPath("/path1")
	AddConfigPath("/path2")

	// 重置
	ResetConfigPaths()

	paths := GetConfigPaths()
	// 重置后应该只包含默认路径
	if len(paths) != 1 || paths[0] != "." {
		t.Errorf("重置后应只包含默认路径，实际: %v", paths)
	}
}

// TestGetConfigFile 测试获取配置文件路径
func TestGetConfigFile(t *testing.T) {
	tmpDir := t.TempDir()
	configContent := []byte("test: value")
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, configContent, 0644); err != nil {
		t.Fatalf("创建测试配置文件失败: %v", err)
	}

	Reset()

	originalDir, _ := os.Getwd()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("切换目录失败: %v", err)
	}
	defer func() {
		os.Chdir(originalDir)
		Reset()
	}()

	if err := Init(); err != nil {
		t.Fatalf("Init() 失败: %v", err)
	}

	configFile := GetConfigFile()
	if configFile == "" {
		t.Error("期望获取配置文件路径，实际为空")
	}
}

// TestLoadConfigFromEnv 测试从环境变量加载配置
func TestLoadConfigFromEnv(t *testing.T) {
	Reset()

	// 设置环境变量
	os.Setenv("TEST_SERVER_PORT", "8888")
	defer os.Unsetenv("TEST_SERVER_PORT")

	LoadConfigFromEnv("TEST")

	// 注意：需要配合 AutomaticEnv() 使用
	viper.SetEnvPrefix("TEST")
	viper.AutomaticEnv()

	if port := viper.GetInt("server_port"); port != 8888 {
		t.Errorf("期望从环境变量读取端口 8888，实际 %d", port)
	}
}

// TestLoadConfigFromMap 测试从 Map 加载配置
func TestLoadConfigFromMap(t *testing.T) {
	Reset()

	configMap := map[string]any{
		"server": map[string]any{
			"port": 7070,
			"host": "testhost",
		},
		"app": map[string]any{
			"name": "mapapp",
		},
	}

	LoadConfigFromMap(configMap)

	// 验证配置值
	if port := GetInt("server.port"); port != 7070 {
		t.Errorf("期望端口 7070，实际 %d", port)
	}

	if host := GetString("server.host"); host != "testhost" {
		t.Errorf("期望 host testhost，实际 %s", host)
	}

	if name := GetString("app.name"); name != "mapapp" {
		t.Errorf("期望应用名 mapapp，实际 %s", name)
	}
}

// TestInit_FileNotFound 测试配置文件不存在的情况
func TestInit_FileNotFound(t *testing.T) {
	tmpDir := t.TempDir()

	Reset()
	defer Reset()

	originalDir, _ := os.Getwd()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("切换目录失败: %v", err)
	}
	defer os.Chdir(originalDir)

	// 在没有配置文件的目录中初始化
	err := Init()
	if err == nil {
		t.Error("期望返回错误，实际返回 nil")
	}
}

// TestInit_DuplicateInit 测试重复初始化
func TestInit_DuplicateInit(t *testing.T) {
	tmpDir := t.TempDir()
	configContent := []byte("test: value")
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, configContent, 0644); err != nil {
		t.Fatalf("创建测试配置文件失败: %v", err)
	}

	Reset()

	originalDir, _ := os.Getwd()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("切换目录失败: %v", err)
	}
	defer func() {
		os.Chdir(originalDir)
		Reset()
	}()

	// 第一次初始化
	if err := Init(); err != nil {
		t.Fatalf("第一次 Init() 失败: %v", err)
	}

	// 第二次初始化（应该跳过）
	if err := Init(); err != nil {
		t.Fatalf("第二次 Init() 不应失败: %v", err)
	}

	// 验证只初始化了一次
	if !IsInitialized() {
		t.Error("配置应该已初始化")
	}
}

// TestGetConfigPaths 测试获取配置路径
func TestGetConfigPaths(t *testing.T) {
	// 先重置以确保干净的初始状态
	ResetConfigPaths()

	// 未添加路径时，应返回默认路径
	paths := GetConfigPaths()
	if len(paths) != 1 || paths[0] != "." {
		t.Errorf("未添加路径时应返回默认路径，实际: %v", paths)
	}

	// 添加路径
	AddConfigPath("/custom/path1")
	AddConfigPath("/custom/path2")
	paths = GetConfigPaths()
	// AddConfigPath 会覆盖默认路径，所以只有添加的路径
	if len(paths) != 2 {
		t.Errorf("添加 2 个路径后应返回 2 个路径，实际: %v", paths)
	}

	// 重置后，应恢复默认路径
	ResetConfigPaths()
	paths = GetConfigPaths()
	if len(paths) != 1 || paths[0] != "." {
		t.Errorf("重置后应返回默认路径，实际: %v", paths)
	}
}
