package constant

const (
	JsonFormat       LogFormat = "jsonFormat"
	TextFormat       LogFormat = "textFormat"
	CommonFormat     LogFormat = "commonFormat"
	BeidouJSONFormat LogFormat = "beidouJson"
)

const Hostname = "hostname"
const ClientIP = "clientIP"
const Method = "method"
const Path = "path"
const Body = "body"
const Referer = "referer"
const DataLength = "dataLength"
const ClientUserAgent = "clientUserAgent"
const Headers = "heads"
const StatusCode = "statusCode"
const Latency = "latency"

type LogFormat string
