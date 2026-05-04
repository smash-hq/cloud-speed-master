package utils

import (
	"encoding/json"
	"fmt"

	"github.com/shopspring/decimal"
)

// ==================== 金额换算工具（元/分） ====================

// FenPrecision 分的精度（小数位数）
const FenPrecision = 2

// YuanToFen 将元（decimal）转换为分（int64）
// 例如：100.00 元 → 10000 分
func YuanToFen(yuan decimal.Decimal) int64 {
	// 乘以 100 并取整
	return yuan.Mul(decimal.NewFromInt(100)).IntPart()
}

// YuanStringToFen 将元字符串转换为分（int64）
// 例如："100.00" → 10000
func YuanStringToFen(yuanStr string) (int64, error) {
	if yuanStr == "" {
		return 0, fmt.Errorf("yuan amount is empty")
	}

	yuan, err := decimal.NewFromString(yuanStr)
	if err != nil {
		return 0, fmt.Errorf("invalid yuan amount: %v", err)
	}

	return YuanToFen(yuan), nil
}

// FenToYuan 将分（int64）转换为元（decimal）
// 例如：10000 分 → 100.00 元
func FenToYuan(fen int64) decimal.Decimal {
	return decimal.NewFromInt(fen).Div(decimal.NewFromInt(100))
}

// FenToYuanString 将分（int64）转换为元字符串（保留两位小数）
// 例如：10000 分 → "100.00"
func FenToYuanString(fen int64) string {
	return FenToYuan(fen).StringFixed(FenPrecision)
}

// ParseYuan 解析用户输入的金额字符串为分（int64）
// 支持格式：100.00, 100, 100.0000 等
func ParseYuan(input string) (int64, error) {
	if input == "" {
		return 0, fmt.Errorf("amount is empty")
	}

	yuan, err := decimal.NewFromString(input)
	if err != nil {
		return 0, fmt.Errorf("invalid amount format: %v", err)
	}

	// 验证金额不能为负数
	if yuan.LessThan(decimal.Zero) {
		return 0, fmt.Errorf("amount cannot be negative")
	}

	// 验证金额不能为0
	if yuan.Equal(decimal.Zero) {
		return 0, fmt.Errorf("amount cannot be zero")
	}

	// 转换为分
	fen := YuanToFen(yuan)

	if fen <= 0 {
		return 0, fmt.Errorf("amount is too small")
	}

	return fen, nil
}

// FormatYuan 将分格式化为前端展示的元字符串
func FormatYuan(fen int64) string {
	return FenToYuanString(fen)
}

// ValidateAmount 验证金额是否有效
func ValidateAmount(fen int64) bool {
	return fen > 0
}

// ==================== Decimal 金额工具 ====================

// DecimalYuan 表示以"元"为单位的金额（用于 JSON 序列化和前端交互）
type DecimalYuan struct {
	decimal.Decimal
}

// NewDecimalYuan 创建 DecimalYuan
func NewDecimalYuan(yuan decimal.Decimal) DecimalYuan {
	return DecimalYuan{yuan}
}

// NewDecimalYuanFromFen 从分创建 DecimalYuan
func NewDecimalYuanFromFen(fen int64) DecimalYuan {
	return DecimalYuan{FenToYuan(fen)}
}

// NewDecimalYuanFromString 从字符串创建 DecimalYuan
func NewDecimalYuanFromString(s string) (DecimalYuan, error) {
	d, err := decimal.NewFromString(s)
	if err != nil {
		return DecimalYuan{}, err
	}
	return DecimalYuan{d}, nil
}

// ToFen 将元转换为分
func (y DecimalYuan) ToFen() int64 {
	return YuanToFen(y.Decimal)
}

// String 返回格式化字符串（保留两位小数）
func (y DecimalYuan) String() string {
	return y.Decimal.StringFixed(FenPrecision)
}

// MarshalJSON 实现 JSON 序列化（输出字符串格式，如 "100.00"）
func (y DecimalYuan) MarshalJSON() ([]byte, error) {
	return json.Marshal(y.String())
}

// UnmarshalJSON 实现 JSON 反序列化（支持字符串和数字）
func (y *DecimalYuan) UnmarshalJSON(data []byte) error {
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	switch val := v.(type) {
	case string:
		d, err := decimal.NewFromString(val)
		if err != nil {
			return err
		}
		y.Decimal = d
	case float64:
		y.Decimal = decimal.NewFromFloat(val)
	case json.Number:
		d, err := decimal.NewFromString(string(val))
		if err != nil {
			return err
		}
		y.Decimal = d
	default:
		return fmt.Errorf("unsupported type for DecimalYuan: %T", v)
	}

	return nil
}

// Add 金额相加
func AddYuan(a, b DecimalYuan) DecimalYuan {
	return DecimalYuan{a.Decimal.Add(b.Decimal)}
}

// Subtract 金额相减
func SubtractYuan(a, b DecimalYuan) DecimalYuan {
	return DecimalYuan{a.Decimal.Sub(b.Decimal)}
}

// Multiply 金额相乘
func MultiplyYuan(yuan DecimalYuan, multiplier decimal.Decimal) DecimalYuan {
	return DecimalYuan{yuan.Decimal.Mul(multiplier)}
}

// Compare 比较金额
func CompareYuan(a, b DecimalYuan) int {
	return a.Decimal.Cmp(b.Decimal)
}

// IsZero 判断是否为零
func IsZeroYuan(yuan DecimalYuan) bool {
	return yuan.Decimal.IsZero()
}

// IsPositive 判断是否为正数
func IsPositiveYuan(yuan DecimalYuan) bool {
	return yuan.Decimal.GreaterThan(decimal.Zero)
}

// IsNegative 判断是否为负数
func IsNegativeYuan(yuan DecimalYuan) bool {
	return yuan.Decimal.LessThan(decimal.Zero)
}

// Max 返回较大值
func MaxYuan(a, b DecimalYuan) DecimalYuan {
	if a.Decimal.GreaterThan(b.Decimal) {
		return a
	}
	return b
}

// Min 返回较小值
func MinYuan(a, b DecimalYuan) DecimalYuan {
	if a.Decimal.LessThan(b.Decimal) {
		return a
	}
	return b
}

// SumYuan 计算多个金额的总和
func SumYuan(amounts ...DecimalYuan) DecimalYuan {
	sum := decimal.Zero
	for _, a := range amounts {
		sum = sum.Add(a.Decimal)
	}
	return DecimalYuan{sum}
}

// SumFen 计算多个分的总和
func SumFen(fens ...int64) int64 {
	var sum int64
	for _, f := range fens {
		sum += f
	}
	return sum
}
