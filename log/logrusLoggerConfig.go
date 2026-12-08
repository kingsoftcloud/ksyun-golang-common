package log

import (
	"fmt"
	"net/http"
	"os"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	globalConstant "github.com/kingsoftcloud/ksyun-golang-common/constant"
	"github.com/kingsoftcloud/ksyun-golang-common/log/constant"
	"github.com/kingsoftcloud/ksyun-golang-common/log/formatter"
	"github.com/lestrrat-go/file-rotatelogs"
	"github.com/rifflock/lfshook"
	"github.com/sirupsen/logrus"
)

type LoggersConfig struct {
	HostName       string
	AppName        string             //系统名称
	Env            string             //部署环境，用于北斗 JSON 日志
	LogPath        string             //日志路径
	LogLevel       string             //日志级别 info|  debug
	Format         constant.LogFormat //日志格式 json|text | 自定义
	ConsoleLog     bool               //控制台日志
	MaxHistory     time.Duration      //日志保留时间
	RollingPolicy  time.Duration      //日志滚动时间
	RotationByHour bool               //按小时切割（启用后不创建软链）
}

// 默认配置
func defaultConfig(config *LoggersConfig) {
	if config.LogLevel == "" {
		config.LogLevel = "info"
	}
	if config.LogPath == "" {
		config.LogPath = "/data/logs/" + config.AppName
	}
	if config.MaxHistory <= 0 {
		config.MaxHistory = 30 * 24 * time.Hour
	}
	if config.RotationByHour {
		config.RollingPolicy = time.Hour
	} else if config.RollingPolicy <= 0 {
		config.RollingPolicy = time.Hour * 24
	}

	if len(config.Format) <= 0 {
		config.Format = constant.TextFormat
	}

	//判断日志路径是否存在
	if _, err := os.Stat(config.LogPath); os.IsNotExist(err) {
		logrus.Infof("path:%s not exist", config.LogPath)
		//创建日志路径
		err := os.MkdirAll(config.LogPath, 0755)
		if err != nil {
			panic(fmt.Sprintf("create log path occur error:%s", err.Error()))
		}
	}

}

func (logConfig *LoggersConfig) InitLoggersLogger() {
	defaultConfig(logConfig)

	//调用方法，文件行号
	logrus.SetReportCaller(true)

	// 设置日志格式
	formatter := setupLogFormatter(logConfig)
	logrus.SetFormatter(formatter)

	//输出控制台
	if logConfig.ConsoleLog {
		logrus.SetOutput(os.Stdout)
	}

	// 设置日志级别为info以上
	switch logConfig.LogLevel {
	case "info":
		logrus.SetLevel(logrus.InfoLevel)
	case "debug":
		logrus.SetLevel(logrus.DebugLevel)
	default:
		logrus.SetLevel(logrus.InfoLevel)
	}

	// 设置日志路径
	logFilePath := logConfig.LogPath
	initLogHook(logFilePath, fmt.Sprintf("%s_%s_%s", logConfig.AppName, logConfig.HostName, "info"), logConfig, logrus.InfoLevel)
	initLogHook(logFilePath, fmt.Sprintf("%s_%s_%s", logConfig.AppName, logConfig.HostName, "error"), logConfig, logrus.ErrorLevel)
	initLogHook(logFilePath, fmt.Sprintf("%s_%s_%s", logConfig.AppName, logConfig.HostName, "warn"), logConfig, logrus.WarnLevel)
	initLogHook(logFilePath, fmt.Sprintf("%s_%s_%s", logConfig.AppName, logConfig.HostName, "debug"), logConfig, logrus.DebugLevel)
}

func initLogHook(logFilePath string, logName string, logConfig *LoggersConfig, level logrus.Level) {
	logFullName := fmt.Sprintf("%s/%s", logFilePath, logName)

	var pattern string
	var opts []rotatelogs.Option
	if logConfig.RotationByHour {
		pattern = logFullName + "_%Y%m%d%H.log"
	} else {
		pattern = logFullName + "_%Y%m%d.log"
		opts = append(opts, rotatelogs.WithLinkName(logFullName+".log"))
	}
	opts = append(opts,
		rotatelogs.WithMaxAge(logConfig.MaxHistory),
		rotatelogs.WithRotationTime(logConfig.RollingPolicy),
	)
	writer, _ := rotatelogs.New(pattern, opts...)

	var writeMap lfshook.WriterMap
	switch level {
	case logrus.InfoLevel:
		writeMap = lfshook.WriterMap{
			logrus.PanicLevel: writer,
			logrus.FatalLevel: writer,
			logrus.ErrorLevel: writer,
			logrus.WarnLevel:  writer,
			logrus.InfoLevel:  writer,
			logrus.DebugLevel: writer,
		}
	case logrus.DebugLevel:
		writeMap = lfshook.WriterMap{
			logrus.DebugLevel: writer,
		}
	case logrus.WarnLevel:
		writeMap = lfshook.WriterMap{
			logrus.WarnLevel: writer,
		}
	case logrus.ErrorLevel:
		writeMap = lfshook.WriterMap{
			logrus.ErrorLevel: writer,
		}
	default:
		panic("unhandled default case")
	}

	// 配置 lfshook
	formatter := setupLogFormatter(logConfig)
	newHook := lfshook.NewHook(writeMap, formatter)
	logrus.AddHook(newHook)
}

func (logConfig *LoggersConfig) InitGinAccessLog(engine *gin.Engine) {
	engine.Use(initAccessLog(logConfig), gin.Recovery())

}

func initAccessLog(logConfig *LoggersConfig) gin.HandlerFunc {
	defaultConfig(logConfig)

	ginLog := logrus.New()

	//调用方法，文件行号
	ginLog.SetReportCaller(true)

	// 设置日志格式
	logFormatter := setupLogFormatter(logConfig)
	ginLog.SetFormatter(logFormatter)

	//输出控制台
	if logConfig.ConsoleLog {
		logrus.SetOutput(os.Stdout)
	}

	//根据gin的mode来设置logrus的loglevel
	if gin.Mode() == gin.DebugMode {
		ginLog.SetLevel(logrus.DebugLevel)
	} else {
		//Release Mode
		ginLog.SetLevel(logrus.InfoLevel)
	}

	// 设置日志路径
	logFilePath := logConfig.LogPath
	var accessPattern string
	var accessOpts []rotatelogs.Option
	if logConfig.RotationByHour {
		accessPattern = logFilePath + "/http_access_%Y%m%d%H.log"
	} else {
		accessPattern = logFilePath + "/http_access_%Y%m%d.log"
		accessOpts = append(accessOpts, rotatelogs.WithLinkName(logFilePath+"/http_access.log"))
	}
	accessOpts = append(accessOpts,
		rotatelogs.WithMaxAge(logConfig.MaxHistory),
		rotatelogs.WithRotationTime(logConfig.RollingPolicy),
	)
	writer, _ := rotatelogs.New(accessPattern, accessOpts...)

	writeMap := lfshook.WriterMap{
		logrus.PanicLevel: writer,
		logrus.FatalLevel: writer,
		logrus.ErrorLevel: writer,
		logrus.WarnLevel:  writer,
		logrus.InfoLevel:  writer,
		logrus.DebugLevel: writer,
	}

	// 配置 lfshook
	newHook := lfshook.NewHook(writeMap, logFormatter)
	ginLog.AddHook(newHook)

	return func(c *gin.Context) {
		//开始时间
		start := time.Now()

		//请求路径
		path := c.Request.RequestURI

		//放行
		c.Next()

		//结束时间
		stop := time.Now()

		//计算耗时
		latency := stop.Sub(start).Seconds()
		elapsedSeconds := fmt.Sprintf("%.3f", latency) + "s"

		//状态码
		statusCode := c.Writer.Status()

		//客户端ip
		clientIP := c.ClientIP()

		//客户端userAgent
		clientUserAgent := c.Request.UserAgent()

		//请求来源
		referer := c.Request.Referer()

		//数据长度
		dataLength := c.Writer.Size()
		if dataLength < 0 {
			dataLength = 0
		}

		//requestId
		requestId := c.GetString(globalConstant.HEADER_X_KSC_REQUEST_ID)

		entry := ginLog.WithFields(logrus.Fields{
			globalConstant.HEADER_X_KSC_REQUEST_ID: requestId,
			constant.StatusCode:                    statusCode,
			constant.Latency:                       elapsedSeconds,
			constant.ClientIP:                      clientIP,
			constant.Method:                        c.Request.Method,
			constant.Path:                          path,
			constant.Referer:                       referer,
			constant.DataLength:                    dataLength,
			constant.ClientUserAgent:               clientUserAgent,
		})

		//设置请求头
		requestHead := c.Request.Header
		builder := NewFieldsBuilder()
		for k, v := range requestHead {
			builder.With(k, v)
		}
		entry = entry.WithFields(builder.Build())

		if logConfig.Format == constant.BeidouJSONFormat {
			entry = entry.WithContext(c.Request.Context()).WithFields(logrus.Fields{
				globalConstant.HEADER_X_TID: c.GetString(globalConstant.HEADER_X_TID),
				"method":                    c.Request.Method, "route": c.FullPath(),
				"status": statusCode, "latency_ms": stop.Sub(start).Milliseconds(), "size": dataLength,
			})
			switch {
			case len(c.Errors) > 0:
				entry.WithField("error_code", "http.server_error").Error(c.Errors.ByType(gin.ErrorTypePrivate).String())
			case statusCode >= http.StatusInternalServerError:
				entry.WithField("error_code", "http.server_error").Error("http.access")
			case statusCode >= http.StatusBadRequest:
				entry.Warn("http.access")
			default:
				entry.Info("http.access")
			}
			return
		}

		if len(c.Errors) > 0 {
			entry.Error(c.Errors.ByType(gin.ErrorTypePrivate).String())
		} else {
			//msg := fmt.Sprintf("%s - %s [%s] \"%s %s\" %d %d \"%s\" \"%s\" (%dms)", clientIP, hostname, time.Now().Format("2006-01-02 15:04:05"), c.Request.Method, path, statusCode, dataLength, referer, clientUserAgent, latency)
			if statusCode >= http.StatusInternalServerError {
				entry.Error()
			} else if statusCode >= http.StatusBadRequest {
				entry.Warn()
			} else {
				entry.Info()
			}
		}
	}
}

func setupLogFormatter(config *LoggersConfig) logrus.Formatter {
	format := config.Format
	if format == constant.BeidouJSONFormat {
		hostname := config.HostName
		if hostname == "" {
			hostname, _ = os.Hostname()
		}
		return &formatter.BeidouJSON{
			ServiceName: config.AppName,
			Env:         config.Env,
			Hostname:    hostname,
		}
	}
	//json 格式
	if format == constant.JsonFormat {
		return &logrus.JSONFormatter{
			TimestampFormat:   "2006-01-02 15:04:05",
			DisableHTMLEscape: true,
		}
	}

	//文本格式
	if format == constant.TextFormat {
		return &logrus.TextFormatter{
			ForceColors:     true,
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
			DisableSorting:  false,
			SortingFunc: func(keys []string) {
				sort.Slice(keys, func(i, j int) bool {
					return len(keys[i]) > len(keys[j])
				})
			},
			DisableLevelTruncation: true,
		}
	}

	//自定义格式
	if format == constant.CommonFormat {
		return &formatter.CommonFormat{}
	}

	//默认文本格式
	return &logrus.TextFormatter{
		ForceColors:     true,
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
		DisableSorting:  false,
		SortingFunc: func(keys []string) {
			sort.Slice(keys, func(i, j int) bool {
				return len(keys[i]) > len(keys[j])
			})
		},
		DisableLevelTruncation: true,
	}
}
