package xxljob

import (
	"context"
	"ezone.ksyun.com/ezone/ksyun-online/ksyun-golang-common/constant"
	"github.com/sirupsen/logrus"
	"github.com/xxl-job/xxl-job-executor-go"
)

type DocsCenterJob struct {
	//定时任务
}

func (job DocsCenterJob) RegisterJob() {
	XXLJOBExecute.RegTask("testJob1", TestJob1)
	XXLJOBExecute.RegTask("testJob2", TestJob2)

}

func TestJob1(cxt context.Context, param *xxl.RunReq) string {
	logrus.WithField(constant.HEADER_X_KSC_REQUEST_ID, xxl.Int64ToStr(param.LogID)).Info("test1 one task" + param.ExecutorHandler + " param：" + param.ExecutorParams + " log_id:" + xxl.Int64ToStr(param.LogID))
	return "test1 done"
}

func TestJob2(cxt context.Context, param *xxl.RunReq) string {
	logrus.WithField(constant.HEADER_X_KSC_REQUEST_ID, xxl.Int64ToStr(param.LogID)).Infof("test2 one task" + param.ExecutorHandler + " param：" + param.ExecutorParams + " log_id:" + xxl.Int64ToStr(param.LogID))
	return "test2 done"
}
