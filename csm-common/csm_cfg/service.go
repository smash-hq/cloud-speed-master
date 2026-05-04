package csm_cfg

// ServiceCfg 服务配置
type ServiceCfg struct {
	Name     string `json:"name" yaml:"name" mapstructure:"name"` // 服务名称
	Port     int    `json:"port" yaml:"port" mapstructure:"port"` // 端口号
	GRPCPort int    `json:"grpcPort" yaml:"grpc_port" mapstructure:"grpc_port"`
	Endpoint string `json:"endpoint" yaml:"endpoint" mapstructure:"endpoint"` // 代登录跳转地址前缀
}

// GetServiceName 获取服务名称
func (s ServiceCfg) GetServiceName() string {
	return s.Name
}
