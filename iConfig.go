package config

// Config 数据库配置接口
// 抽象不同数据库的连接配置，当前实现：MysqlConfig
type Config interface {
	// GetDSN 获取数据源名称
	// 返回可直接用于 sql.Open 的连接字符串
	GetDSN() string

	// GetDatabaseName 获取数据库名称
	// 用于日志记录和连接管理
	GetDatabaseName() string
}
