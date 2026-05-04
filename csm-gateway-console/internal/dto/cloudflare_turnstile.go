package dto

import "time"

// TurnstileResponse 定义 Cloudflare 返回的 JSON 结构
type TurnstileResponse struct {
	Success     bool      `json:"success"`
	ErrorCodes  []string  `json:"error-codes"`
	ChallengeTS time.Time `json:"challenge_ts"`
	Hostname    string    `json:"hostname"`
}

// VerifyResult 验证结果
type VerifyResult struct {
	Success    bool      // 验证是否成功
	ErrorCodes []string  // 错误码列表
	Hostname   string    // 发起验证的主机名
	Timestamp  time.Time // 验证时间
}
