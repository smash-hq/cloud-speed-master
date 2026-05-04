package csm_cfg

// LoggerCfg log 配置
type LoggerCfg struct {
	Level      string `json:"level,omitempty" yaml:"level" mapstructure:"level"`                   // 日志级别：debug, info, warn, error
	Filename   string `json:"filename,omitempty" yaml:"filename" mapstructure:"filename"`          // 日志文件路径
	MaxSize    int    `json:"max_size,omitempty" yaml:"max_size" mapstructure:"max_size"`          // 单个文件最大大小 (MB)
	MaxBackups int    `json:"max_backups,omitempty" yaml:"max_backups" mapstructure:"max_backups"` // 保留旧文件的最大数量
	MaxAge     int    `json:"max_age,omitempty" yaml:"max_age" mapstructure:"max_age"`             // 文件保留天数
	Compress   bool   `json:"compress,omitempty" yaml:"compress" mapstructure:"compress"`          // 是否压缩
}
