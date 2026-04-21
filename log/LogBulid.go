package log

import (
	"context"
	"ezone.ksyun.com/ezone/ksyun-online/ksyun-golang-common/constant"
	"github.com/sirupsen/logrus"
)

type FieldsBuilder struct {
	fields logrus.Fields
}

// NewFieldsBuilder creates a new FieldsBuilder.
func NewFieldsBuilder() *FieldsBuilder {
	return &FieldsBuilder{fields: make(logrus.Fields)}
}

// Add adds a key-value pair to the fields.
func (fb *FieldsBuilder) With(key string, value interface{}) *FieldsBuilder {
	fb.fields[key] = value
	return fb
}

// Build returns the constructed logrus.Fields.
func (fb *FieldsBuilder) Build() logrus.Fields {
	return fb.fields
}

func WithRequestId(cxt context.Context) logrus.Fields {
	requestId := getValue(cxt, constant.HEADER_X_KSC_REQUEST_ID)
	fields := NewFieldsBuilder().With(constant.HEADER_X_KSC_REQUEST_ID, requestId).Build()
	return fields
}

func getValue(ctx context.Context, key string) interface{} {
	if ctx == nil {
		return ""
	}
	return ctx.Value(key)
}
