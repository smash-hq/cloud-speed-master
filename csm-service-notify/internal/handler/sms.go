package handler

import (
	"context"

	"csm-common/log"

	"csm-protocol/pb"

	"go.uber.org/zap"
)

// SendSms 发送短信
func (s *Notify) SendSms(ctx context.Context, req *pb.SendSmsRequest) (*pb.SendSmsResponse, error) {
	log.GetLogger().Info("SendSms request",
		zap.Int64("user_id", req.UserId),
		zap.String("phone", req.Phone),
		zap.Int32("type", int32(req.Type)))

	messageID, err := s.sms.SendSms(ctx, req)
	if err != nil {
		log.GetLogger().Error("SendSms failed", zap.Error(err))
		return nil, err
	}

	return &pb.SendSmsResponse{
		Header:    newHeader(ctx),
		MessageId: messageID,
	}, nil
}
