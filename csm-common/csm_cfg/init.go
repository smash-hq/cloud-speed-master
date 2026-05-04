package csm_cfg

import (
	"fmt"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

const (
	Filename = "application.yaml"
)

var Conf *Config

// Load 初始化配置
// 默认使用config-release.yaml配置文件
func Load(filename string) {
	if filename == "" {
		filename = Filename
	}

	// 配置文件配置
	v := viper.New()
	v.SetConfigFile(filename)
	v.SetConfigType("yaml")
	err := v.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("Fatal error config file: %s \n", err))
	}

	// 配置文件改变时重新进行序列化
	v.WatchConfig()
	v.OnConfigChange(func(e fsnotify.Event) {
		fmt.Println("config file changed:", e.Name)
		if err = v.Unmarshal(Conf); err != nil {
			fmt.Println(err)
		}
	})

	// 序列化配置文件
	if err = v.Unmarshal(&Conf); err != nil {
		panic(err)
	}

	// 初始化 HTTP 客户端配置（如果配置了）
	initHTTPClientConfig()
}

func GetConfig() *Config {
	return Conf
}
