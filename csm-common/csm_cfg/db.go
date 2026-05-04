package csm_cfg

// DB 数据库配置
type DB struct {
	Driver  string `yaml:"driver" mapstructure:"driver"`     // 数据库类型：mysql, postgres
	DSN     string `yaml:"dsn" mapstructure:"dsn"`           // 数据源连接
	MaxOpen int    `yaml:"max_open" mapstructure:"max_open"` // 最大打开连接数
	MaxIdle int    `yaml:"max_idle" mapstructure:"max_idle"` // 最大空闲连接数
	MaxLife int    `yaml:"max_life" mapstructure:"max_life"` // 连接最大生命周期（秒）
}
