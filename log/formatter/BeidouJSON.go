package formatter

import (
	"encoding/json"
	"fmt"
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
	traceID, spanID := resolveTraceIDs(
		trace.GetTraceID(), trace.GetSpanID(),
		field("trace_id", constant.HEADER_X_TID), field("span_id"),
	)
	traceIDPrefix, _, _ := strings.Cut(traceID, ".")
	data := map[string]interface{}{
		"timestamp": entry.Time.UTC().Format(time.RFC3339Nano),
		"level":     entry.Level.String(), "message": entry.Message,
		"service_name": f.ServiceName, "env": f.Env, "hostname": f.Hostname,
		"trace_id": traceIDPrefix, "trace_id_full": traceID, "span_id": spanID,
		"request_id": field("request_id", constant.HEADER_X_KSC_REQUEST_ID),
		"error_code": field("error_code"), "stack_trace": field("stack_trace"),
	}
	extra := make(map[string]json.RawMessage, len(entry.Data))
	for key, value := range entry.Data {
		encoded, err := json.Marshal(value)
		if err != nil {
			encoded, _ = json.Marshal(fmt.Sprint(value))
		}
		if _, reserved := data[key]; reserved || key == "fields" {
			extra[key] = encoded
		} else {
			data[key] = json.RawMessage(encoded)
		}
	}
	if len(extra) != 0 {
		data["fields"] = extra
	}
	line, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return append(line, '\n'), nil
}

// Prefer the active SkyWalking span. Explicit metadata is a fallback for logs
// emitted outside an active span, such as asynchronously processed requests.
func resolveTraceIDs(activeID string, activeSpan int32, fallbackID, fallbackSpan string) (string, string) {
	if activeID != "" && activeID != "N/A" {
		spanID := ""
		if activeSpan >= 0 {
			spanID = strconv.FormatInt(int64(activeSpan), 10)
		}
		return activeID, spanID
	}
	if fallbackID == "" || fallbackID == "N/A" {
		return "", ""
	}
	return fallbackID, fallbackSpan
}
