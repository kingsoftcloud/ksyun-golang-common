package rest

import (
	"ezone.ksyun.com/ezone/ksyun-online/ksyun-golang-common/util/base"
	"ezone.ksyun.com/ezone/ksyun-online/ksyun-golang-common/util/timex"
)

/**
 * @author chenxushao@kingsoft.com
 */

type RestResult struct {
	Code int `json:"code"`

	Msg string `json:"msg"`

	RequestId string `json:"requestId"`

	ServTime string `json:"servTime"`

	Data interface{} `json:"data"`
}

func Success(data interface{}) *RestResult {
	result := RestResult{}
	result.RequestId = base.NewUuid()
	result.Code = 200
	result.Msg = "ok"
	result.ServTime = timex.CurrTimeGet()
	result.Data = data
	return &result
}

func Failure(errorMsg string) *RestResult {
	result := RestResult{}
	result.RequestId = base.NewUuid()
	result.Code = 500
	result.Data = ""
	result.Msg = errorMsg
	result.ServTime = timex.CurrTimeGet()
	return &result
}

func FailureWithCode(code int, errorMsg string) *RestResult {
	result := RestResult{}
	result.RequestId = base.NewUuid()
	result.Code = code
	result.Msg = errorMsg
	result.ServTime = timex.CurrTimeGet()
	return &result
}
