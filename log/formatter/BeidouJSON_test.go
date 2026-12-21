package formatter

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/kingsoftcloud/ksyun-golang-common/constant"
	"github.com/sirupsen/logrus"
)

func TestBeidouJSON(t *testing.T) {
	entry := logrus.NewEntry(logrus.New()).WithContext(context.WithValue(
		context.Background(), constant.HEADER_X_KSC_REQUEST_ID, "req-123",
	)).WithFields(logrus.Fields{
		constant.HEADER_X_TID: "d511c7ccf2d911f1a3a0fa163e5edf08.134857.40084762734630001",
		"error_code":          "example.failed",
		"Authorization":       "sensitive-header",
	})
	entry.Message = "update nacosConfig data: sensitive-config"
	entry.Data["message"] = "business message field"
	entry.Data["unsupported"] = complex(1, 2)
	entry.Level = logrus.ErrorLevel
	entry.Time = time.Date(2026, 12, 8, 12, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	line, err := (&BeidouJSON{ServiceName: "contact-api", Env: "test"}).Format(entry)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(line, []byte("\n")) != 1 {
		t.Fatalf("unexpected JSON line: %s", line)
	}
	var data map[string]interface{}
	if err := json.Unmarshal(line, &data); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"timestamp": "2026-12-08T04:00:00Z", "level": "error", "service_name": "contact-api",
		"env": "test", "request_id": "req-123", "trace_id": "d511c7ccf2d911f1a3a0fa163e5edf08.134857.40084762734630001", "error_code": "example.failed",
		"message": entry.Message, "Authorization": "sensitive-header", "unsupported": "(1+2i)",
	} {
		if data[key] != want {
			t.Errorf("%s = %v, want %q", key, data[key], want)
		}
	}
	if _, exists := data["trace_id_full"]; exists {
		t.Errorf("unexpected trace_id_full field: %v", data["trace_id_full"])
	}
	if fields, ok := data["fields"].(map[string]interface{}); !ok || fields["message"] != "business message field" {
		t.Errorf("business message field was not preserved: %v", data["fields"])
	}
}
