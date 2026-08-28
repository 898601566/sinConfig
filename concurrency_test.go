package config

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// TestConcurrentReads 测试并发读取配置
func TestConcurrentReads(t *testing.T) {
	tmpDir := t.TempDir()
	configContent := []byte(`
server:
  port: 8080
  host: localhost
app:
  name: testapp
`)
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, configContent, 0644); err != nil {
		t.Fatalf("创建测试配置文件失败: %v", err)
	}

	Reset()
	originalDir, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(originalDir)
	defer Reset()

	if err := Init(); err != nil {
		t.Fatalf("Init() 失败: %v", err)
	}

	// 并发读取配置
	const goroutines = 100
	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			// 执行各种读取操作
			GetString("server.host")
			GetInt("server.port")
			GetBool("server.debug")
			GetString("app.name")
			IsSet("server.port")
			AllKeys()
		}()
	}

	wg.Wait()
}

// TestConcurrentWrites 测试并发写入配置
func TestConcurrentWrites(t *testing.T) {
	tmpDir := t.TempDir()
	configContent := []byte(`test: value`)
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, configContent, 0644); err != nil {
		t.Fatalf("创建测试配置文件失败: %v", err)
	}

	Reset()
	originalDir, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(originalDir)
	defer Reset()

	if err := Init(); err != nil {
		t.Fatalf("Init() 失败: %v", err)
	}

	// 并发写入配置
	const goroutines = 50
	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func(n int) {
			defer wg.Done()
			Set("test.key", n)
			GetString("test.key")
		}(i)
	}

	wg.Wait()
}

// TestConcurrentMixedOperations 测试混合读写操作
func TestConcurrentMixedOperations(t *testing.T) {
	tmpDir := t.TempDir()
	configContent := []byte(`
server:
  port: 8080
  host: localhost
`)
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, configContent, 0644); err != nil {
		t.Fatalf("创建测试配置文件失败: %v", err)
	}

	Reset()
	originalDir, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(originalDir)
	defer Reset()

	if err := Init(); err != nil {
		t.Fatalf("Init() 失败: %v", err)
	}

	// 并发混合读写
	const goroutines = 100
	var wg sync.WaitGroup
	wg.Add(goroutines * 2)

	for i := 0; i < goroutines; i++ {
		// 读操作
		go func() {
			defer wg.Done()
			GetString("server.host")
			GetInt("server.port")
			AllSettings()
		}()

		// 写操作
		go func(n int) {
			defer wg.Done()
			Set("temp.key", n)
			GetString("temp.key")
		}(i)
	}

	wg.Wait()
}

// TestConcurrentInit 测试并发初始化
func TestConcurrentInit(t *testing.T) {
	tmpDir := t.TempDir()
	configContent := []byte(`test: value`)
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, configContent, 0644); err != nil {
		t.Fatalf("创建测试配置文件失败: %v", err)
	}

	Reset()
	originalDir, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(originalDir)
	defer Reset()

	// 并发初始化（应该只有一个成功）
	const goroutines = 10
	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			_ = Init()
		}()
	}

	wg.Wait()

	// 验证配置已成功初始化
	if !IsInitialized() {
		t.Error("配置应该已初始化")
	}
}

// TestConcurrentConfigPaths 测试并发配置路径操作
func TestConcurrentConfigPaths(t *testing.T) {
	const goroutines = 50
	var wg sync.WaitGroup
	wg.Add(goroutines)

	// 并发添加配置路径
	for i := 0; i < goroutines; i++ {
		go func(n int) {
			defer wg.Done()
			path := filepath.Join(os.TempDir(), "config", "test")
			AddConfigPath(path)
			GetConfigPaths()
		}(i)
	}

	wg.Wait()

	// 重置以清理
	ResetConfigPaths()
}
