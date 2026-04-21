package middleware

import (
	"bytes"
	"github.com/gin-gonic/gin"
	"regexp"
)

var allowAcceptValues = []string{
	"application/javascript",
}

type responseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w responseWriter) Write(b []byte) (int, error) {
	return w.body.Write(b)
}

func JsonPResponseMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		writer := &responseWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = writer

		c.Next()

		accept := c.Query("_ACCEPT")
		callback := c.Query("jsonp_callback")

		for _, value := range allowAcceptValues {
			if value == accept && isValidCallback(callback) {
				content := writer.body.String()
				content = callback + " && " + callback + "(" + content + ")"
				writer.body.Reset()
				writer.body.WriteString(content)
			}
		}

		writer.ResponseWriter.Write(writer.body.Bytes())
	}
}

func isValidCallback(callback string) bool {
	match, _ := regexp.MatchString(`^\w+$`, callback)
	return match
}
