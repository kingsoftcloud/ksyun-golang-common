package formatter

import (
	"bytes"
	"ezone.ksyun.com/ezone/ksyun-online/ksyun-golang-common/constant"
	"fmt"
	"github.com/sirupsen/logrus"
	"path"
	"path/filepath"
	"strings"
)

const (
	red    = 31
	yellow = 33
	blue   = 36
	gray   = 37
)

type CommonFormat struct{}

func (m *CommonFormat) Format(entry *logrus.Entry) ([]byte, error) {
	var b *bytes.Buffer
	if entry.Buffer != nil {
		b = entry.Buffer
	} else {
		b = &bytes.Buffer{}
	}

	requestId := entry.Data[constant.HEADER_X_KSC_REQUEST_ID]
	if requestId == nil && entry.Context != nil {
		//上下文中取
		requestId = entry.Context.Value(constant.HEADER_X_KSC_REQUEST_ID)
	}

	tractId := entry.Data[constant.HEADER_X_TID]
	if tractId == nil && entry.Context != nil {
		//上下文中取
		tractId = entry.Context.Value(constant.HEADER_X_TID)
	}

	newLog := fmt.Sprintf("TID:%v", tractId)

	newLog += fmt.Sprintf("|%v", requestId)

	//time | level
	timestamp := entry.Time.Format("2006-01-02 15:04:05")
	newLog += fmt.Sprintf("|%v|%v", timestamp, entry.Level)

	// Custom fields
	for k, v := range entry.Data {
		if k == constant.HEADER_X_KSC_REQUEST_ID {
			continue
		}
		if k == constant.HEADER_X_TID {
			continue
		}
		if strings.EqualFold(k, "Cookie") {
			//Cookie 不打印
			continue
		}

		newLog += fmt.Sprintf("|%v = %v", k, v)
	}

	// Caller information
	if entry.HasCaller() {
		fName := filepath.Base(entry.Caller.File)
		funcName := path.Base(entry.Caller.Function)
		newLog += fmt.Sprintf(" |%s:%d|%s", getColorizedPath(fName), entry.Caller.Line, getColorizedFunc(funcName))
	}

	newLog += fmt.Sprintf(" |%v\n", entry.Message)

	b.WriteString(newLog)
	return b.Bytes(), nil
}

func getColorizedLevel(level logrus.Level) int {
	switch level {
	case logrus.DebugLevel:
		return gray
	case logrus.InfoLevel:
		return blue
	case logrus.WarnLevel:
		return yellow
	case logrus.ErrorLevel, logrus.FatalLevel, logrus.PanicLevel:
		return red
	default:
		return blue
	}
}

func getColorizedPath(path string) string {
	return fmt.Sprintf("\x1b[%dm%s\x1b[0m", blue, path) // Blue color
}

func getColorizedFunc(funcName string) string {
	return fmt.Sprintf("\x1b[35m%s\x1b[0m", funcName) // Magenta color
}
