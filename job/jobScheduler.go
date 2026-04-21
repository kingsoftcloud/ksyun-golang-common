package job

import (
	"github.com/go-co-op/gocron"
	"github.com/sirupsen/logrus"
	"sync"
	"time"
)

var (
	CC   *gocron.Scheduler
	once sync.Once
)

func init() {
}

// getScheduler 是一个辅助函数，用于初始化 gocron.Scheduler
func getScheduler() *gocron.Scheduler {
	timezone, _ := time.LoadLocation("Asia/Shanghai")
	return gocron.NewScheduler(timezone)
}

// StartCronScheduler 启动 cron 单例实例
func StartCronScheduler() {
	once.Do(func() {
		CC = getScheduler()
		CC.StartAsync()
		logrus.Infof("gocron begin")
	})
}

// StopCronScheduler 停止 cron 单例实例
func StopCronScheduler() {
	if CC != nil {
		CC.Stop()
	}
}
