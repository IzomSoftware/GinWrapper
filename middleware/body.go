package middleware

import (
	"bytes"
	"net/http"

	"github.com/IzomSoftware/GinWrapper/configuration"
	"github.com/IzomSoftware/GinWrapper/response"
	"github.com/gin-gonic/gin"
)

type captureWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (C *captureWriter) Write(b []byte) (int, error) {
	_, err := C.body.Write(b)
	if err != nil {
		return 0, err
	}
	return C.ResponseWriter.Write(b)
}

func (C *captureWriter) WriteString(s string) (int, error) {
	_, err := C.body.WriteString(s)
	if err != nil {
		return 0, err
	}
	return C.ResponseWriter.WriteString(s)
}

func CaptureBody(c *gin.Context) *bytes.Buffer {
	bodyWriter := &captureWriter{ResponseWriter: c.Writer, body: &bytes.Buffer{}}
	c.Writer = bodyWriter
	return bodyWriter.body
}

func MaxBodyBytes(maxBytes func() int64, minimum int64, config configuration.ReverseProxyMode) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit := maxBytes()
		if limit < minimum {
			limit = minimum
		}
		if c.Request.ContentLength > limit {
			response.Abort(c, http.StatusRequestEntityTooLarge, config)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		c.Next()
	}
}
