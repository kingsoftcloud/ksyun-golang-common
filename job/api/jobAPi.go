package api

type Job interface {
	Run() error

	GetJobName() string

	GetTags() []string

	//分钟 小时 日期 月份 星期几
	//*/5 * * * * 表示每隔 5 分钟执行一次
	//0 2 * * * 表示每天凌晨 2 点执行一次
	//0 0 1 * * 表示每月的第一天凌晨执行一次
	//0 0 * * 1 表示每周一凌晨执行一次
	GetCronExpr() string
}
