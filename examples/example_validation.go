// Package main 配置验证示例
//
// 本文件展示了如何使用 config 包的验证功能：
// - 验证模式验证
// - 结构体标签验证
// - 默认值应用
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/898601566/sinConfig"
	"github.com/898601566/sinConfig/validator"
)

func main() {
	// 初始化配置
	if err := config.Init(); err != nil {
		log.Fatalf("配置初始化失败: %v", err)
	}

	// 示例 1：使用验证模式验证配置
	fmt.Println("=== 示例 1：验证模式验证 ===")
	example1()

	// 示例 2：使用结构体标签验证
	fmt.Println("\n=== 示例 2：结构体标签验证 ===")
	example2()

	// 示例 3：应用默认值
	fmt.Println("\n=== 示例 3：应用默认值 ===")
	example3()
}

// 示例 1：使用验证模式验证配置
func example1() {
	// 创建验证模式
	schema := validator.NewSchema().
		Field("server.port", true, &validator.Range{Min: 1, Max: 65535}).
		Field("server.host", true, &validator.Required{}).
		Field("database.mysql.username", true, &validator.Required{}).
		Field("database.mysql.database_name", true, &validator.Required{})

	// 验证配置
	if err := config.ValidateConfig(schema); err != nil {
		log.Printf("配置验证失败: %v\n", err)
		return
	}

	fmt.Println("配置验证通过")
	fmt.Printf("服务端口: %d\n", config.GetInt("server.port"))
	fmt.Printf("服务主机: %s\n", config.GetString("server.host"))
}

// 示例 2：使用结构体标签验证
type ServerConfig struct {
	Port    int    `validate:"required,min=1,max=65535" mapstructure:"port"`
	Host    string `validate:"required" mapstructure:"host"`
	Debug   bool   `mapstructure:"debug"`
	Timeout string `validate:"min=1" mapstructure:"timeout"`
}

func example2() {
	var serverConfig ServerConfig

	// 从配置文件加载
	if err := config.UnmarshalKey("server", &serverConfig); err != nil {
		log.Printf("加载配置失败: %v\n", err)
		return
	}

	// 验证配置
	if err := config.ValidateStruct(&serverConfig); err != nil {
		log.Printf("配置验证失败: %v\n", err)
		return
	}

	fmt.Println("结构体验证通过")
	fmt.Printf("配置: %+v\n", serverConfig)
}

// 示例 3：应用默认值
type AppConfig struct {
	Port    int           `default:"8080" mapstructure:"port"`
	Host    string        `default:"localhost" mapstructure:"host"`
	Timeout time.Duration `default:"30s" mapstructure:"timeout"`
	Debug   bool          `default:"false" mapstructure:"debug"`
}

func example3() {
	var appConfig AppConfig

	// 从配置文件加载（可能有些字段没有配置）
	if err := config.UnmarshalKey("app", &appConfig); err != nil {
		log.Printf("加载配置失败: %v\n", err)
		return
	}

	// 应用默认值
	if err := config.ApplyDefaults(&appConfig); err != nil {
		log.Printf("应用默认值失败: %v\n", err)
		return
	}

	fmt.Println("默认值应用成功")
	fmt.Printf("配置: %+v\n", appConfig)
}
