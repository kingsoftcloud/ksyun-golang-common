package api

// RequestIDGetter 定义获取 Request ID 的接口
type RequestIDGetter interface {
	GetRequestID() string
}
