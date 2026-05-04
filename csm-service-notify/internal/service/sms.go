package service

import (
	"context"
	"fmt"

	"csm-common/log"

	"csm-protocol/pb"

	"go.uber.org/zap"
)

// SMS 短信服务（模拟 Google Firebase SMS）
// 注意：实际的 Google Firebase SMS 需要配置服务账号和 API
type SMS struct {
	projectID string
	enabled   bool
}

// NewSMSService 创建短信服务
func NewSMSService(projectID string) *SMS {
	return &SMS{
		projectID: projectID,
		enabled:   true, // 实际项目中应该检查 Firebase 配置是否有效
	}
}

// SendSms 发送短信
func (s *SMS) SendSms(ctx context.Context, req *pb.SendSmsRequest) (string, error) {
	log.GetLogger().Info("Sending SMS",
		zap.Int64("user_id", req.UserId),
		zap.String("phone", req.Phone),
		zap.Int32("type", int32(req.Type)))

	if !s.enabled {
		log.GetLogger().Warn("SMS service is disabled, skipping send")
		// 返回一个模拟的 message_id
		messageID := fmt.Sprintf("sms_%d_%s", req.UserId, req.Phone)
		return messageID, nil
	}

	// 构建短信内容
	var message string
	switch req.Type {
	case pb.SmsType_SMS_TYPE_VERIFY_CODE:
		code := req.Params["code"]
		if code == "" {
			code = "123456" // 默认验证码
		}
		message = fmt.Sprintf("CMS\n您的验证码是：%s，5 分钟内有效。如非本人操作，请忽略。", code)
	case pb.SmsType_SMS_TYPE_NOTIFY:
		content := req.Params["content"]
		if content == "" {
			content = "您有一条新通知"
		}
		message = content
	case pb.SmsType_SMS_TYPE_MARKETING:
		message = req.Params["content"]
	default:
		message = "您有一条新消息"
	}

	log.GetLogger().Info("SMS content", zap.String("message", message))

	// TODO: 这里集成 Google Firebase SMS API
	// 实际项目中需要使用 Firebase Admin SDK 发送短信
	// 参考：https://firebase.google.com/docs/auth/admin/start

	// 模拟发送成功
	messageID := fmt.Sprintf("sms_%d_%s", req.UserId, req.Phone)
	log.GetLogger().Info("SMS sent successfully",
		zap.Int64("user_id", req.UserId),
		zap.String("phone", req.Phone),
		zap.String("message_id", messageID))

	return messageID, nil
}

// SendVerifyCode 发送验证码短信
func (s *SMS) SendVerifyCode(ctx context.Context, phone string) (string, error) {
	// 生成 6 位验证码
	code := fmt.Sprintf("%06d", 123456) // 实际应该使用随机数

	return s.SendSms(ctx, &pb.SendSmsRequest{
		Phone: phone,
		Type:  pb.SmsType_SMS_TYPE_VERIFY_CODE,
		Params: map[string]string{
			"code": code,
		},
	})
}
