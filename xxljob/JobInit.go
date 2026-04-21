package xxljob

import (
	"fmt"
	"strings"
	"sync"

	"ezone.ksyun.com/ezone/ksyun-online/ksyun-golang-common/util/mapper"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/xxl-job/xxl-job-executor-go"
)

type JobConfig struct {
	ServerAddr    string //xxl-job-admin地址
	AccessToken   string //请求令牌(默认为空)
	ExecutorIp    string //ip,可自动获取
	ExecutorPort  string //默认9999（此处要与gin服务启动port必需一至）
	JobHandleName string ///执行器名称
}

var XXLJOBExecute xxl.Executor

func (config JobConfig) InitXXlJob(e *gin.Engine) {
	config.initJob()
	registerGin(e)
}

// xxlLogrusLogger 将xxl-job内部日志路由到logrus，避免直接fmt.Println输出到控制台
type xxlLogrusLogger struct {
	registryOnce sync.Once
}

func (l *xxlLogrusLogger) Info(format string, a ...interface{}) {
	msg := fmt.Sprintf(format, a...)
	if strings.Contains(msg, "执行器注册成功") {
		l.registryOnce.Do(func() {
			logrus.Info(msg)
		})
		return
	}
	logrus.Info(msg)
}

func (l *xxlLogrusLogger) Error(format string, a ...interface{}) {
	logrus.Errorf(format, a...)
}

// 初始化执行器
func (config JobConfig) initJob() {
	logrus.Infof("initXXLJob begin:%s", mapper.ToJson(config))

	config.checkConfig()

	opts := []xxl.Option{
		xxl.ServerAddr(config.ServerAddr),     //xxl-job-admin地址
		xxl.AccessToken(config.AccessToken),   //请求令牌(默认为空)
		xxl.ExecutorPort(config.ExecutorPort), //默认9999（此处要与gin服务启动port必需一至）
		xxl.RegistryKey(config.JobHandleName), //执行器名称
		xxl.SetLogger(&xxlLogrusLogger{}),     //路由日志到logrus
	}

	//指定ip注册
	if len(config.ExecutorIp) > 0 {
		opts = append(opts, xxl.ExecutorIp(config.ExecutorIp))
	}

	exec := xxl.NewExecutor(opts...)
	exec.Init()
	XXLJOBExecute = exec
	logrus.Infof("xxl-job-executor-go init success")
}

// 配置检查
func (config JobConfig) checkConfig() {
	if len(config.ServerAddr) <= 0 {
		panic("xxl-job-admin地址地址为空")
	}
	if len(config.AccessToken) <= 0 {
		panic("token为空")
	}
	if len(config.JobHandleName) <= 0 {
		panic("执行器名称为空")
	}

}

// 运维接口
func registerGin(e *gin.Engine) {
	//注册的gin的路由
	e.POST("run", gin.WrapF(XXLJOBExecute.RunTask))
	e.POST("kill", gin.WrapF(XXLJOBExecute.KillTask))
	e.POST("log", gin.WrapF(XXLJOBExecute.TaskLog))
	e.POST("beat", gin.WrapF(XXLJOBExecute.Beat))
	e.POST("idleBeat", gin.WrapF(XXLJOBExecute.IdleBeat))
}

type XXLJob interface {
	RegisterJob()
}
