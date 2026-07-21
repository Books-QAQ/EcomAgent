package errs

import "fmt"

// Code 错误码
type Code int

const (
	// 通用 0-999
	OK           Code = 0
	InternalErr  Code = 500
	ParamErr     Code = 400
	Unauthorized Code = 401
	Forbidden    Code = 403
	NotFound     Code = 404
	RateLimited  Code = 429

	// 用户 1000-1999
	UserNotFound  Code = 1001
	UserExists    Code = 1002
	PasswordWrong Code = 1003
	TokenExpired  Code = 1004
	TokenInvalid  Code = 1005

	// 订单 2000-2999
	OrderNotFound       Code = 2001
	OrderStatusInvalid  Code = 2002
	OrderStatusConflict Code = 2003

	// 物流 3000-3999
	WaybillNotFound     Code = 3001
	TrackNotFound       Code = 3002
	ProviderUnavailable Code = 3003
	ProviderAPIError    Code = 3004

	// 库存 4000-4999
	StockInsufficient Code = 4001
	StockReserved     Code = 4002
	SkuNotFound       Code = 4003

	// Agent 5000-5999
	AgentMaxSteps     Code = 5001
	AgentToolNotFound Code = 5002
	AgentLLMError     Code = 5003
	AgentToolTimeout  Code = 5004
)

var messages = map[Code]string{
	OK:                  "成功",
	InternalErr:         "服务器内部错误",
	ParamErr:            "参数错误",
	Unauthorized:        "未授权",
	Forbidden:           "无权限",
	NotFound:            "资源不存在",
	RateLimited:         "请求过于频繁",
	UserNotFound:        "用户不存在",
	UserExists:          "用户已存在",
	PasswordWrong:       "密码错误",
	TokenExpired:        "Token已过期",
	TokenInvalid:        "Token无效",
	OrderNotFound:       "订单不存在",
	OrderStatusInvalid:  "订单状态无效",
	OrderStatusConflict: "订单状态冲突",
	WaybillNotFound:     "运单不存在",
	TrackNotFound:       "物流轨迹不存在",
	ProviderUnavailable: "物流商不可用",
	ProviderAPIError:    "物流商接口异常",
	StockInsufficient:   "库存不足",
	StockReserved:       "库存已预占",
	SkuNotFound:         "SKU不存在",
	AgentMaxSteps:       "Agent推理超出最大步数",
	AgentToolNotFound:   "Agent工具不存在",
	AgentLLMError:       "LLM调用失败",
	AgentToolTimeout:    "Agent工具调用超时",
}

// Error 业务错误
type Error struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("[%d] %s: %s", e.Code, e.Message, e.Detail)
}

// New 创建业务错误
func New(code Code, detail string) *Error {
	msg, ok := messages[code]
	if !ok {
		msg = "未知错误"
	}
	return &Error{Code: code, Message: msg, Detail: detail}
}

// Newf 格式化创建
func Newf(code Code, format string, args ...any) *Error {
	return New(code, fmt.Sprintf(format, args...))
}
