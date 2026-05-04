package csm_cfg

// RedisCfg redis 配置
// 每个微服务独立配置自己的 Redis DB，互不干涉
type RedisCfg struct {
	Host         string `json:"host" yaml:"host" mapstructure:"host"`
	Port         string `json:"port" yaml:"port" mapstructure:"port"`
	Password     string `json:"password" yaml:"password" mapstructure:"password"`
	DB           int    `json:"db" yaml:"db" mapstructure:"db"`                                 // 当前服务使用的 Redis DB 编号（0-15）
	PoolSize     int    `json:"poolSize" yaml:"pool_size" mapstructure:"pool_size"`             // 连接池数量
	MinIdle      int    `json:"minIdle" yaml:"min_idle" mapstructure:"min_idle"`                // 最小空闲数
	DialTimeout  int    `json:"dialTimeout" yaml:"dial_timeout" mapstructure:"dial_timeout"`    // 连接超时（秒）
	ReadTimeout  int    `json:"readTimeout" yaml:"read_timeout" mapstructure:"read_timeout"`    // 读取超时（秒）
	WriteTimeout int    `json:"writeTimeout" yaml:"write_timeout" mapstructure:"write_timeout"` // 写入超时（秒）
}
