// Package config 提供统一的配置管理功能
//
// 本包基于 Viper 实现，支持多种配置格式、环境变量、配置热重载、结构体绑定和配置验证。
//
// # 基本使用
//
//	// 初始化配置（默认读取 config.yaml）
//	if err := config.Init(); err != nil {
//	    log.Fatalf("配置初始化失败: %v", err)
//	}
//
//	// 读取配置
//	port := config.GetInt("server.port")
//	host := config.GetString("server.host")
//
// # MySQL 配置
//
//	var mysqlConfig config.MysqlConfig
//	config.UnmarshalKey("database.mysql", &mysqlConfig)
//	dsn := mysqlConfig.GetDSN()
//
// # 配置验证
//
//	schema := validator.NewSchema().
//	    Field("server.port", true, &validator.Range{Min: 1, Max: 65535})
//	config.ValidateConfig(schema)
package config
