package handler

import (
	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-notify/internal/service"
)

// Notify 通知服务实现（gRPC Handler）
type Notify struct {
	pb.UnimplementedNotifyServiceServer
	sms             *service.SMS
	email           *service.Email
	internalMessage *service.InternalMessage
	customerService *service.CustomerService
	bulletin        *service.Bulletin
	templateService *service.Template
}

// NewNotify 创建通知服务
func NewNotify() *Notify {
	return &Notify{}
}

// SetEmailService 设置邮件服务（用于外部注入配置）
func (s *Notify) SetEmailService(emailSvc *service.Email) {
	s.email = emailSvc
}

// SetSMSService 设置短信服务（用于外部注入配置）
func (s *Notify) SetSMSService(smsSvc *service.SMS) {
	s.sms = smsSvc
}

// SetCustomerService 客服服务（用于外部注入数据库仓储）
func (s *Notify) SetCustomerService(customerSvc *service.CustomerService) {
	s.customerService = customerSvc
}

// SetInternalMessageService 设置站内信服务（用于外部注入数据库仓储）
func (s *Notify) SetInternalMessageService(internalMsgSvc *service.InternalMessage) {
	s.internalMessage = internalMsgSvc
}

// SetBulletinService 设置公告服务（用于外部注入数据库仓储）
func (s *Notify) SetBulletinService(bulletinSvc *service.Bulletin) {
	s.bulletin = bulletinSvc
}

// SetTemplateService 设置通知模板服务（用于外部注入数据库仓储）
func (s *Notify) SetTemplateService(templateSvc *service.Template) {
	s.templateService = templateSvc
}
