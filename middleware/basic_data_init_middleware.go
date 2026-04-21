package middleware

import (
	"ezone.ksyun.com/ezone/ksyun-online/ksyun-golang-common/constant"
	"ezone.ksyun.com/ezone/ksyun-online/ksyun-golang-common/util/ip"
	"fmt"
	"github.com/apache/skywalking-go/toolkit/trace"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

const (
	LANG      = "lang"
	XGlobalZh = "zh"
	XGlobalEn = "en"
	XClientIp = "XClientIp"
)

// 获取 TraceID 的函数
//func GetTraceID(ctx context.Context) string {
//	span := trace.ActiveSpan(ctx)
//	if span == nil {
//		return "" // 如果没有活动的 Span，返回空字符串
//	}
//	return span.TraceID() // 返回 TraceID
//}

func BasicDataInit() gin.HandlerFunc {
	return func(c *gin.Context) {
		lang := ""
		xGlobal := c.GetHeader("lang") //可根据自己的定义来确定中英文 默认是中文
		switch xGlobal {
		case "0":
			lang = XGlobalZh
			break
		case "1":
			lang = XGlobalEn
			break
		default:
			lang = XGlobalZh
		}

		kscRequestId := c.GetHeader(constant.HEADER_X_KSC_REQUEST_ID)
		if kscRequestId == "" {
			kscRequestId = uuid.New().String()
		}

		c.Set(constant.HEADER_X_KSC_REQUEST_ID, kscRequestId)
		c.Set(LANG, lang)
		c.Set(XClientIp, ip.GetClientIP(c.Request))

		// Create an entry span with method and URI as the name
		_, err := trace.CreateEntrySpan(fmt.Sprintf("%s:%s", c.Request.Method, c.Request.RequestURI),
			func(headerKey string) (string, error) {
				return c.Request.Header.Get(headerKey), nil
			})
		if err != nil {
			logrus.WithContext(c).Errorf("CreateEntrySpan error: %v", err)
		}

		defer trace.StopSpan()
		traceId := trace.GetTraceID()
		logrus.WithContext(c).Infof("Trace ID: %s", traceId)
		c.Set(constant.HEADER_X_TID, traceId)

		c.Next()
	}
}
