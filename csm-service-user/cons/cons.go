package cons

import "time"

const (
	CaptchaImgHeight = 80
	CaptchaImgWidth  = 180
	CaptchaKeyLong   = 4
	CaptchaMaxSkew   = 0.7
	CaptchaDotCount  = 80
)

// 登录安全策略
const (
	LoginMaxFailAttempts = 5               // 最大密码错误次数，超过后锁定账号
	LoginLockDuration    = 5 * time.Minute // 账号锁定时长
	LoginLockedStatus    = "已锁定"
	LoginNormalStatus    = "正常"
)
