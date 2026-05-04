// Package vendors provides registration functions for all cloud vendor drivers.
package vendors

import (
	"csm-common/log"

	aliyunDriver "github.com/cloud-speed/csm-service-resource/sdk/vendors/aliyun"
	awsDriver "github.com/cloud-speed/csm-service-resource/sdk/vendors/aws"
	cdnetworksDriver "github.com/cloud-speed/csm-service-resource/sdk/vendors/cdnetworks"
	cdnflyDriver "github.com/cloud-speed/csm-service-resource/sdk/vendors/cdnfly"
	"github.com/cloud-speed/csm-service-resource/sdk/vendors/cloudflare"
	dnslaDriver "github.com/cloud-speed/csm-service-resource/sdk/vendors/dnsla"
	googleDriver "github.com/cloud-speed/csm-service-resource/sdk/vendors/google"
	tencentDriver "github.com/cloud-speed/csm-service-resource/sdk/vendors/tencent"
)

// InitRegister 初始化并注册所有云厂商驱动
// 每个厂商驱动都实现了统一的 Driver 接口，支持多种资源类型（CDN、DNS、OSS、DB）
func InitRegister() {
	// 注册 Cloudflare 驱动
	cloudflare.Register()
	log.GetLogger().Info("Cloudflare driver registered successfully")

	// 注册阿里云驱动
	aliyunDriver.Register()
	log.GetLogger().Info("Aliyun driver registered successfully")

	// 注册腾讯云驱动
	tencentDriver.Register()
	log.GetLogger().Info("Tencent driver registered successfully")

	// 注册 AWS 驱动
	awsDriver.Register()
	log.GetLogger().Info("AWS driver registered successfully")

	// 注册 CDNfly 驱动
	cdnflyDriver.Register()
	log.GetLogger().Info("CDNfly driver registered successfully")

	// 注册 Google Cloud 驱动
	googleDriver.Register()
	log.GetLogger().Info("Google Cloud driver registered successfully")

	// 注册 CDNetworks 驱动
	cdnetworksDriver.Register()
	log.GetLogger().Info("CDNetworks driver registered successfully")

	// 注册 DNSLA 驱动
	dnslaDriver.Register()
	log.GetLogger().Info("DNSLA driver registered successfully")

	// TODO: 其他厂商驱动待迁移完成后取消注释并实现
}
