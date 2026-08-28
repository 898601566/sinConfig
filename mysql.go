package config

import (
	"fmt"
	"strings"
)

// MysqlConfig MySQL 数据库配置结构体
// 实现 Config 接口，可通过 UnmarshalKey 从配置文件的 database.mysql 节点加载
type MysqlConfig struct {
	Host         string `mapstructure:"host"`          // 主机地址
	Port         string `mapstructure:"port"`          // 端口
	Username     string `mapstructure:"username"`      // 用户名
	Password     string `mapstructure:"password"`      // 密码
	DatabaseName string `mapstructure:"database_name"` // 数据库名
	Charset      string `mapstructure:"charset"`       // 字符集（默认 utf8mb4）
	Parsetime    string `mapstructure:"parsetime"`     // 时间解析（默认 True）
	Timeout      string `mapstructure:"timeout"`       // 连接超时
	ReadTimeout  string `mapstructure:"read_timeout"`  // 读超时
	WriteTimeout string `mapstructure:"write_timeout"` // 写超时
}

// DefaultMysqlConfig 返回默认的 MySQL 配置
// 默认连接本机 3306 端口，字符集 utf8mb4，连接/读写超时均为秒级
// Host、Username、Password、DatabaseName 等业务字段需调用方自行填充
func DefaultMysqlConfig() *MysqlConfig {
	return &MysqlConfig{
		Host:         "localhost",
		Port:         "3306",
		Charset:      "utf8mb4",
		Parsetime:    "True",
		Timeout:      "10s",
		ReadTimeout:  "30s",
		WriteTimeout: "30s",
	}
}

// buildParams 构建查询参数列表
// 只包含非空字段对应的参数，供 GetDSN 和 GetConnectionURL 共用
func (myConfig *MysqlConfig) buildParams() []string {
	params := []string{}

	if myConfig.Charset != "" {
		params = append(params, "charset="+myConfig.Charset)
	}
	if myConfig.Parsetime != "" {
		params = append(params, "parseTime="+myConfig.Parsetime)
	}
	if myConfig.Timeout != "" {
		params = append(params, "timeout="+myConfig.Timeout)
	}
	if myConfig.ReadTimeout != "" {
		params = append(params, "readTimeout="+myConfig.ReadTimeout)
	}
	if myConfig.WriteTimeout != "" {
		params = append(params, "writeTimeout="+myConfig.WriteTimeout)
	}

	return params
}

// GetDSN 生成 MySQL 数据源名称（DSN）
// 格式：username:password@tcp(host:port)/dbname?charset=utf8mb4&parseTime=True&loc=Local
// 时区固定使用本地时区（loc=Local）
func (myConfig *MysqlConfig) GetDSN() string {
	if myConfig == nil {
		return ""
	}

	// 基础 DSN 格式
	// 格式：username:password@protocol(address)/dbname
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s",
		myConfig.Username,
		myConfig.Password,
		myConfig.Host,
		myConfig.Port,
		myConfig.DatabaseName,
	)

	// 构建查询参数
	params := myConfig.buildParams()

	// 添加时区参数（默认使用本地时区）
	params = append(params, "loc=Local")

	// 如果有参数，添加到 DSN
	if len(params) > 0 {
		dsn += "?" + strings.Join(params, "&")
	}

	return dsn
}

// GetDatabaseName 获取数据库名称
func (myConfig *MysqlConfig) GetDatabaseName() string {
	if myConfig == nil {
		return ""
	}
	return myConfig.DatabaseName
}

// Validate 验证 MySQL 配置的有效性
// 流程：依次检查 Host、Port、Username、DatabaseName 四个必填字段
// 注意：Password 允许为空（无密码连接场景）
func (myConfig *MysqlConfig) Validate() error {
	if myConfig.Host == "" {
		return fmt.Errorf("MySQL Host 不能为空")
	}
	if myConfig.Port == "" {
		return fmt.Errorf("MySQL Port 不能为空")
	}
	if myConfig.Username == "" {
		return fmt.Errorf("MySQL Username 不能为空")
	}
	if myConfig.DatabaseName == "" {
		return fmt.Errorf("MySQL DatabaseName 不能为空")
	}
	return nil
}

// GetConnectionURL 获取连接 URL
// 格式：mysql://username:password@host:port/dbname?charset=utf8mb4...
// 与 GetDSN 的区别：URL 格式适用于通用连接工具，DSN 格式适用于 go-sql-driver/mysql
func (myConfig *MysqlConfig) GetConnectionURL() string {
	if myConfig == nil {
		return ""
	}

	url := fmt.Sprintf("mysql://%s:%s@%s:%s/%s",
		myConfig.Username,
		myConfig.Password,
		myConfig.Host,
		myConfig.Port,
		myConfig.DatabaseName,
	)

	// 使用共享参数构建函数
	params := myConfig.buildParams()
	if len(params) > 0 {
		url += "?" + strings.Join(params, "&")
	}

	return url
}

// 编译期检查：确保 MysqlConfig 实现 Config 接口
var _ Config = (*MysqlConfig)(nil)
