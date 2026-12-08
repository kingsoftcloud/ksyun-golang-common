package formatter

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/apache/skywalking-go/toolkit/trace"
	"github.com/kingsoftcloud/ksyun-golang-common/constant"
	"github.com/sirupsen/logrus"
)

// BeidouJSON writes newline-delimited JSON for the Beidou file collector.
type BeidouJSON struct {
	ServiceName string
	Env         string
	Hostname    string
}

func (f *BeidouJSON) Format(entry *logrus.Entry) ([]byte, error) {
	field := func(keys ...string) string {
		for _, key := range keys {
			if value, ok := entry.Data[key].(string); ok && value != "" {
				return value
			}
			if entry.Context != nil {
				if value, ok := entry.Context.Value(key).(string); ok && value != "" {
					return value
				}
			}
		}
		return ""
	}
	traceID := field("trace_id", constant.HEADER_X_TID)
	if traceID == "" || traceID == "N/A" {
		traceID = ""
	}
	spanID := field("span_id")
	if activeID := trace.GetTraceID(); activeID != "" && activeID != "N/A" {
		if traceID == "" {
			traceID = activeID
		}
		if span := trace.GetSpanID(); spanID == "" && traceID == activeID && span >= 0 {
			spanID = strconv.FormatInt(int64(span), 10)
		}
	}
	message := entry.Message
	for _, prefix := range []string{"config init end", "init nacos config:", "update nacosconfig data:", "[request]"} {
		if strings.HasPrefix(strings.ToLower(message), prefix) {
			message = "log details omitted"
			break
		}
	}
	data := map[string]interface{}{
		"timestamp": entry.Time.UTC().Format(time.RFC3339Nano),
		"level":     entry.Level.String(), "message": message,
		"service_name": f.ServiceName, "env": f.Env, "hostname": f.Hostname,
		"trace_id": traceID, "span_id": spanID,
		"request_id": field("request_id", constant.HEADER_X_KSC_REQUEST_ID),
		"error_code": field("error_code"), "stack_trace": field("stack_trace"),
	}
	for _, key := range []string{"method", "route", "status", "latency_ms", "size"} {
		if value, ok := entry.Data[key]; ok {
			data[key] = value
		}
	}
	line, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return append(line, '\n'), nil
}
