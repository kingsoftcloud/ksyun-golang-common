package hook

import (
	"context"
	"ezone.ksyun.com/ezone/ksyun-online/ksyun-golang-common/constant"
	"ezone.ksyun.com/ezone/ksyun-online/ksyun-golang-common/log/api"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

// RequestIdHook 结构体
type RequestIdHook struct {
	RequestIDGetter api.RequestIDGetter
}

func (hook *RequestIdHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (hook *RequestIdHook) Fire(entry *logrus.Entry) error {
	requestID := hook.getRequestIDFromContext()
	// 添加 requestId 到日志字段
	entry.Data["requestId"] = requestID

	ctx := context.WithValue(context.Background(), constant.HEADER_X_KSC_REQUEST_ID, requestID)
	entry.Context = ctx

	return nil
}

func (hook *RequestIdHook) getRequestIDFromContext() string {
	// 调用应用程序提供的实现获取 Request ID
	if hook.RequestIDGetter != nil {
		return hook.RequestIDGetter.GetRequestID()
	}

	// 默认值，如果应用程序未提供实现，则返回一个默认的 Request ID
	newUUID, _ := uuid.NewUUID()
	return newUUID.String()
}
